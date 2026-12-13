// Package netguard keeps outgoing HTTP requests that a user asks for away
// from the server's own network: loopback, private ranges, link-local
// addresses (including cloud metadata at 169.254.169.254) and similar.
package netguard

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ErrForbiddenAddress means the target resolves to an address the server
// must not call on a user's behalf.
var ErrForbiddenAddress = errors.New("адрес во внутренней сети запрещён")

// ErrInvalidURL means the URL is not an absolute http(s) URL.
var ErrInvalidURL = errors.New("нужен адрес вида http:// или https://")

// Ranges that the netip.Addr helpers below do not cover.
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),  // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),   // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),  // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),    // reserved, includes broadcast
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64 can reach private IPv4
	netip.MustParsePrefix("64:ff9b:1::/48"), // local-use NAT64
	netip.MustParsePrefix("2002::/16"),      // 6to4 can embed private IPv4
}

// IsPublic reports whether addr is an ordinary internet address.
func IsPublic(addr netip.Addr) bool {
	addr = addr.Unmap()

	if !addr.IsValid() ||
		addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsUnspecified() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() {
		return false
	}

	for _, prefix := range blockedPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}

	return true
}

// ValidateURL checks the form of a URL before any request is made.
func ValidateURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, ErrInvalidURL
	}

	if addr, err := netip.ParseAddr(u.Hostname()); err == nil && !IsPublic(addr) {
		return nil, ErrForbiddenAddress
	}

	return u, nil
}

// control runs after DNS resolution and before each connection, so it also
// covers redirects and names that resolve to a private address.
func control(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrForbiddenAddress, address)
	}

	if !IsPublic(addrPort.Addr()) {
		return fmt.Errorf("%w: %s", ErrForbiddenAddress, addrPort.Addr())
	}

	return nil
}

// NewClient returns an HTTP client that connects only to public addresses.
// It ignores proxy settings, which would otherwise hide the real target.
func NewClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout: timeout,
		Control: control,
	}

	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               nil,
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: timeout,
			MaxIdleConns:        10,
			IdleConnTimeout:     30 * time.Second,
		},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("слишком много перенаправлений")
			}
			return nil
		},
	}
}
