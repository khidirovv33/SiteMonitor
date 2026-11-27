package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"database/sql"
	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/model"
	"sitemonitor/internal/service"
)

type SiteHandler struct {
	service            SiteService
	checkResultService CheckResultService
}

func NewSiteHandler(
	s SiteService,
	checkResults CheckResultService,
) *SiteHandler {
	return &SiteHandler{
		service:            s,
		checkResultService: checkResults,
	}
}

func (h *SiteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateSiteRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	site := model.Site{
		UserID: int(userID),
		Name:   request.Name,
		URL:    request.URL,
	}

	err = h.service.Create(r.Context(), &site)
	if err != nil {
		http.Error(w, "Не удалось создать сайт", http.StatusInternalServerError)
		return
	}

	response := dto.SiteResponse{
		ID:        site.ID,
		UserID:    site.UserID,
		Name:      site.Name,
		URL:       site.URL,
		CreatedAt: site.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *SiteHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	site, err := h.service.GetByID(r.Context(), id)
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

	response := dto.SiteResponse{
		ID:        site.ID,
		UserID:    site.UserID,
		Name:      site.Name,
		URL:       site.URL,
		CreatedAt: site.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *SiteHandler) GetAllByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	sites, err := h.service.GetAllByUserID(r.Context(), int(userID))
	if err != nil {
		http.Error(w, "Не удалось получить сайты", http.StatusInternalServerError)
		return
	}

	response := make([]dto.SiteResponse, 0, len(sites))

	for _, site := range sites {
		response = append(response, dto.SiteResponse{
			ID:        site.ID,
			UserID:    site.UserID,
			Name:      site.Name,
			URL:       site.URL,
			CreatedAt: site.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *SiteHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	site, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrSiteNotFound) {
			http.Error(w, "Сайт не найден", http.StatusNotFound)
			return
		}

		http.Error(w, "Не удалось получить сайт", http.StatusInternalServerError)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	if int64(site.UserID) != userID {
		http.Error(w, "Нет доступа к этому сайту", http.StatusForbidden)
		return
	}

	var request dto.UpdateSiteRequest

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	updateInput := model.UpdateSiteRequest{
		Name: request.Name,
		URL:  request.URL,
	}

	err = h.service.Update(r.Context(), site, updateInput)
	if err != nil {
		if errors.Is(err, apperrors.ErrEmptySiteName) ||
			errors.Is(err, apperrors.ErrEmptySiteURL) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if errors.Is(err, apperrors.ErrSiteNotFound) {
			http.Error(w, "Сайт не найден", http.StatusNotFound)
			return
		}

		http.Error(w, "Не удалось обновить сайт", http.StatusInternalServerError)
		return
	}

	response := dto.SiteResponse{
		ID:        site.ID,
		UserID:    site.UserID,
		Name:      site.Name,
		URL:       site.URL,
		CreatedAt: site.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *SiteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	site, err := h.service.GetByID(r.Context(), id)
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

	err = h.service.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrSiteNotFound) {
			http.Error(w, "Сайт не найден", http.StatusNotFound)
			return
		}

		http.Error(w, "Не удалось удалить сайт", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SiteHandler) Check(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	site, err := h.service.GetByID(r.Context(), id)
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

	status, duration, checkErr := service.CheckSite(site.URL)

	result := model.CheckResult{
		SiteID:         int64(site.ID),
		ResponseTimeMS: duration,
	}

	if checkErr != nil {
		result.ErrorMessage = sql.NullString{
			String: checkErr.Error(),
			Valid:  true,
		}
	} else {
		result.StatusCode = sql.NullInt64{
			Int64: int64(status),
			Valid: true,
		}
	}

	err = h.checkResultService.Create(r.Context(), &result)
	if err != nil {
		http.Error(w, "Не удалось сохранить результат проверки", http.StatusInternalServerError)
		return
	}

	var statusCode *int64
	if result.StatusCode.Valid {
		statusCode = &result.StatusCode.Int64
	}

	var errorMessage *string
	if result.ErrorMessage.Valid {
		errorMessage = &result.ErrorMessage.String
	}

	response := dto.CheckResultResponse{
		ID:             result.ID,
		SiteID:         result.SiteID,
		StatusCode:     statusCode,
		ResponseTimeMS: result.ResponseTimeMS,
		ErrorMessage:   errorMessage,
		CheckedAt:      result.CheckedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
