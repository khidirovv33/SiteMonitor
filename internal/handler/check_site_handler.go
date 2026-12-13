package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"sitemonitor/internal/netguard"
)

type CheckSiteResponse struct {
	Status     int   `json:"status"`
	DurationMS int64 `json:"duration_ms"`
}

// checkClient connects only to public addresses: without that, anyone could
// make the server call its own network (the database, cloud metadata).
var checkClient = netguard.NewClient(5 * time.Second)

// CheckSiteHandler checks one URL once. It needs a signed-in user.
func CheckSiteHandler(w http.ResponseWriter, r *http.Request) {
	target, err := netguard.ValidateURL(r.URL.Query().Get("url"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		http.Error(w, netguard.ErrInvalidURL.Error(), http.StatusBadRequest)
		return
	}

	start := time.Now()
	resp, err := checkClient.Do(req)
	if errors.Is(err, netguard.ErrForbiddenAddress) {
		http.Error(w, netguard.ErrForbiddenAddress.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "сайт не ответил", http.StatusBadGateway)
		return
	}
	resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CheckSiteResponse{
		Status:     resp.StatusCode,
		DurationMS: time.Since(start).Milliseconds(),
	})
}
