package handler

import (
	"encoding/json"
	"net/http"

	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
)

type UserSettingsHandler struct {
	service UserSettingsService
}

func NewUserSettingsHandler(s UserSettingsService) *UserSettingsHandler {
	return &UserSettingsHandler{
		service: s,
	}
}

// GET /settings
func (h *UserSettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	settings, err := h.service.GetByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "Не удалось получить настройки", http.StatusInternalServerError)
		return
	}

	response := dto.UserSettingsResponse{
		CheckIntervalMinutes:  settings.CheckIntervalMinutes,
		RequestTimeoutSeconds: settings.RequestTimeoutSeconds,
		NotificationsEnabled:  settings.NotificationsEnabled,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// PATCH /settings
func (h *UserSettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	var input dto.UpdateSettingsRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	settings, err := h.service.Update(r.Context(), userID, &input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := dto.UserSettingsResponse{
		CheckIntervalMinutes:  settings.CheckIntervalMinutes,
		RequestTimeoutSeconds: settings.RequestTimeoutSeconds,
		NotificationsEnabled:  settings.NotificationsEnabled,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
