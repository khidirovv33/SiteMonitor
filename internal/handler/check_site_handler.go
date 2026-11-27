package handler

import (
	"encoding/json"
	"net/http"

	"sitemonitor/internal/service"
)

type CheckSiteResponse struct {
	Status     int   `json:"status"`
	DurationMS int64 `json:"duration_ms"`
}

func CheckSiteHandler(w http.ResponseWriter, r *http.Request) {

	url := r.URL.Query().Get("url")

	if url == "" {
		http.Error(w, "Параметр url обязателен", http.StatusBadRequest)
		return
	}

	status, duration, err := service.CheckSite(url)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	result := CheckSiteResponse{
		Status:     status,
		DurationMS: duration,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)

}
