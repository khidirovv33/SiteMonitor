package handler

import (
	"encoding/json"
	"net/http"

	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
)

type NotificationHandler struct {
	service NotificationService
}

func NewNotificationHandler(s NotificationService) *NotificationHandler {
	return &NotificationHandler{
		service: s,
	}
}

func (h *NotificationHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	notifications, err := h.service.GetAllByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "Не удалось получить уведомления", http.StatusInternalServerError)
		return
	}

	response := make([]dto.NotificationResponse, 0, len(notifications))

	for _, notification := range notifications {
		response = append(response, dto.NotificationResponse{
			ID:        notification.ID,
			SiteID:    notification.SiteID,
			Message:   notification.Message,
			IsRead:    notification.IsRead,
			CreatedAt: notification.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
