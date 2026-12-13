package handler

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func checkSite(target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/check?url="+url.QueryEscape(target), nil)
	rec := httptest.NewRecorder()
	CheckSiteHandler(rec, req)
	return rec
}

func TestCheckSiteHandler_RejectsBadURLs(t *testing.T) {
	for _, target := range []string{"", "example.com", "ftp://example.com", "file:///etc/passwd"} {
		if rec := checkSite(target); rec.Code != http.StatusBadRequest {
			t.Errorf("%q: ожидали 400, получили %d", target, rec.Code)
		}
	}
}

func TestCheckSiteHandler_RefusesInternalAddresses(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()

	_, port, _ := net.SplitHostPort(server.Listener.Addr().String())

	targets := []string{
		server.URL,                 // 127.0.0.1
		"http://localhost:" + port, // a name that resolves to loopback
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1:5432",
	}

	for _, target := range targets {
		if rec := checkSite(target); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: ожидали 400, получили %d (%s)", target, rec.Code, rec.Body.String())
		}
	}

	if called {
		t.Error("сервер во внутренней сети не должен получать запрос")
	}
}
