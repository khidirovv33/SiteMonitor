package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"sitemonitor/internal/dto"

	"errors"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/middleware"
)

type CheckResultHandler struct {
	service     CheckResultService
	siteService SiteService
}

func NewCheckResultHandler(
	res CheckResultService,
	sites SiteService,
) *CheckResultHandler {
	return &CheckResultHandler{
		service:     res,
		siteService: sites,
	}
}

func (h *CheckResultHandler) GetBySiteID(w http.ResponseWriter, r *http.Request) {
	siteID, err := strconv.Atoi(r.URL.Query().Get("site_id"))
	if err != nil || siteID <= 0 {
		http.Error(w, "Некорректный site_id", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	site, err := h.siteService.GetByID(r.Context(), siteID)
	if err != nil {
		if errors.Is(err, apperrors.ErrSiteNotFound) {
			http.Error(w, "Сайт не найден", http.StatusNotFound)
			return
		}

		http.Error(w, "Не удалось получить сайт", http.StatusInternalServerError)
		return
	}

	if int64(site.UserID) != userID {
		http.Error(w, "Нет доступа к этому сайту", http.StatusForbidden)
		return
	}

	results, err := h.service.GetBySiteID(r.Context(), siteID)
	if err != nil {
		http.Error(w, "Не удалось получить историю проверок", http.StatusInternalServerError)
		return
	}

	response := make([]dto.CheckResultResponse, 0, len(results))

	for _, result := range results {
		var statusCode *int64
		if result.StatusCode.Valid {
			statusCode = &result.StatusCode.Int64
		}

		var errorMessage *string
		if result.ErrorMessage.Valid {
			errorMessage = &result.ErrorMessage.String
		}

		response = append(response, dto.CheckResultResponse{
			ID:             result.ID,
			SiteID:         result.SiteID,
			StatusCode:     statusCode,
			ResponseTimeMS: result.ResponseTimeMS,
			ErrorMessage:   errorMessage,
			CheckedAt:      result.CheckedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *CheckResultHandler) GetAllByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	results, err := h.service.GetAllByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "Не удалось получить историю проверок", http.StatusInternalServerError)
		return
	}

	response := make([]dto.CheckResultResponse, 0, len(results))

	for _, result := range results {
		var statusCode *int64
		if result.StatusCode.Valid {
			statusCode = &result.StatusCode.Int64
		}

		var errorMessage *string
		if result.ErrorMessage.Valid {
			errorMessage = &result.ErrorMessage.String
		}

		response = append(response, dto.CheckResultResponse{
			ID:             result.ID,
			SiteID:         result.SiteID,
			StatusCode:     statusCode,
			ResponseTimeMS: result.ResponseTimeMS,
			ErrorMessage:   errorMessage,
			CheckedAt:      result.CheckedAt,
			SiteName:       result.SiteName,
			SiteURL:        result.SiteURL,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
