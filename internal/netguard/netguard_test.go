package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestIsPublic(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254",
		"0.0.0.0", "100.64.0.1", "255.255.255.255", "224.0.0.1",
		"::1", "::", "fc00::1", "fe80::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1", "64:ff9b::a00:1",
	}
	for _, s := range blocked {
		if IsPublic(netip.MustParseAddr(s)) {
			t.Errorf("%s должен быть запрещён", s)
		}
	}

	for _, s := range []string{"8.8.8.8", "1.1.1.1", "93.184.216.34", "2606:4700:4700::1111"} {
		if !IsPublic(netip.MustParseAddr(s)) {
			t.Errorf("%s должен быть разрешён", s)
		}
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		raw  string
		want error
	}{
		{"https://example.com", nil},
		{"http://example.com:8080/path?q=1", nil},
		{"", ErrInvalidURL},
		{"example.com", ErrInvalidURL},
		{"ftp://example.com", ErrInvalidURL},
		{"file:///etc/passwd", ErrInvalidURL},
		{"http://", ErrInvalidURL},
		{"http://127.0.0.1:5432", ErrForbiddenAddress},
		{"http://[::1]/", ErrForbiddenAddress},
		{"http://169.254.169.254/latest/meta-data/", ErrForbiddenAddress},
	}

	for _, tt := range tests {
		_, err := ValidateURL(tt.raw)
		if !errors.Is(err, tt.want) && !(err == nil && tt.want == nil) {
			t.Errorf("ValidateURL(%q) = %v, ожидали %v", tt.raw, err, tt.want)
		}
	}
}

// The check happens at connect time, so names that resolve to a private
// address (here "localhost") and redirects are refused too.
func TestNewClient_RefusesPrivateTargets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(2 * time.Second)

	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{server.URL, "http://localhost:" + port} {
		resp, err := client.Get(target)
		if err == nil {
			resp.Body.Close()
			t.Fatalf("запрос к %s должен быть запрещён", target)
		}
		if !errors.Is(err, ErrForbiddenAddress) {
			t.Errorf("ожидали ErrForbiddenAddress для %s, получили %v", target, err)
		}
	}
}
