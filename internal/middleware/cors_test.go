package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func corsRequest(method, origin string) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := CORSMiddleware(next, []string{"https://monitor.example.com", "http://localhost:5173"})

	req := httptest.NewRequest(method, "/sites", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestCORSMiddleware_AllowedOrigin(t *testing.T) {
	rec := corsRequest(http.MethodGet, "https://monitor.example.com")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://monitor.example.com" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("ожидали 200, получили %d", rec.Code)
	}
}

func TestCORSMiddleware_UnknownOrigin(t *testing.T) {
	rec := corsRequest(http.MethodGet, "https://evil.example.com")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("чужой адрес не должен быть разрешён, получили %q", got)
	}
	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, ожидали Origin", got)
	}
}

func TestCORSMiddleware_Preflight(t *testing.T) {
	rec := corsRequest(http.MethodOptions, "http://localhost:5173")

	if rec.Code != http.StatusNoContent {
		t.Errorf("ожидали 204, получили %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Error("ожидали список методов в ответе на preflight")
	}
}
