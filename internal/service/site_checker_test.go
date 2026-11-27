package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckSite_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	status, duration, err := CheckSite(server.URL)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if status != http.StatusOK {
		t.Errorf("ожидали статус %d, получили %d", http.StatusOK, status)
	}

	if duration < 0 {
		t.Errorf("время ответа не может быть отрицательным: %d", duration)
	}
}

func TestCheckSite_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	status, duration, err := CheckSite(server.URL)

	if err != nil {
		t.Fatalf("HTTP 500 не должен возвращать ошибку запроса: %v", err)
	}

	if status != http.StatusInternalServerError {
		t.Errorf("ожидали статус 500, получили %d", status)
	}

	if duration < 0 {
		t.Errorf("время ответа не может быть отрицательным: %d", duration)
	}
}

func TestCheckSite_InvalidURL(t *testing.T) {
	status, duration, err := CheckSite("://invalid-url")

	if err == nil {
		t.Fatal("ожидали ошибку для некорректного URL")
	}

	if status != 0 {
		t.Errorf("ожидали статус 0, получили %d", status)
	}

	if duration != 0 {
		t.Errorf("ожидали duration 0, получили %d", duration)
	}
}

func TestCheckSite_ServerUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	url := server.URL
	server.Close()

	status, duration, err := CheckSite(url)

	if err == nil {
		t.Fatal("ожидали ошибку при недоступном сервере")
	}

	if status != 0 {
		t.Errorf("ожидали статус 0, получили %d", status)
	}

	if duration != 0 {
		t.Errorf("ожидали duration 0, получили %d", duration)
	}
}
