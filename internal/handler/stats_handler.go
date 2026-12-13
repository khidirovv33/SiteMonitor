package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/model"
)

// StatsHandler отдаёт готовые сводки мониторинга вместо всей истории проверок.
type StatsHandler struct {
	service StatsService
}

func NewStatsHandler(service StatsService) *StatsHandler {
	return &StatsHandler{service: service}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}

// Sites — GET /stats/sites?recent=36: сайты пользователя с последними проверками.
func (h *StatsHandler) Sites(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	recent, err := parsePositiveInt(r.URL.Query().Get("recent"), 0)
	if err != nil {
		http.Error(w, "Некорректный recent", http.StatusBadRequest)
		return
	}

	sites, err := h.service.SitesWithRecentChecks(r.Context(), userID, recent)
	if err != nil {
		http.Error(w, "Не удалось получить статусы сайтов", http.StatusInternalServerError)
		return
	}

	response := make([]dto.SiteStatusResponse, 0, len(sites))
	for _, item := range sites {
		checks := make([]dto.CheckResultResponse, 0, len(item.Recent))
		for _, check := range item.Recent {
			checks = append(checks, toCheckResultResponse(check))
		}
		response = append(response, dto.SiteStatusResponse{
			Site: dto.SiteResponse{
				ID:        item.Site.ID,
				UserID:    item.Site.UserID,
				Name:      item.Site.Name,
				URL:       item.Site.URL,
				CreatedAt: item.Site.CreatedAt,
			},
			Recent: checks,
		})
	}

	writeJSON(w, response)
}

// Overview — GET /stats/overview?range=24h|7d|30d: сводка для Dashboard.
func (h *StatsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	rangeName := r.URL.Query().Get("range")
	if rangeName == "" {
		rangeName = "24h"
	}

	overview, err := h.service.Overview(r.Context(), userID, rangeName)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			http.Error(w, "Некорректный range: допустимо 24h, 7d или 30d", http.StatusBadRequest)
			return
		}
		http.Error(w, "Не удалось получить сводку", http.StatusInternalServerError)
		return
	}

	chart := make([]dto.ChartPointResponse, 0, len(overview.Chart))
	for _, point := range overview.Chart {
		chart = append(chart, dto.ChartPointResponse{Time: point.Start, AvgResponseMS: point.AvgResponseMS})
	}

	writeJSON(w, dto.OverviewResponse{
		Uptime:        dto.ComparisonFloat{Current: overview.UptimeNow, Previous: overview.UptimePrev},
		Response:      dto.ComparisonInt{Current: overview.ResponseNow, Previous: overview.ResponsePrev},
		BucketSeconds: overview.BucketSeconds,
		Chart:         chart,
	})
}

// Incidents — GET /incidents?from=RFC3339&active=true&limit=200.
func (h *StatsHandler) Incidents(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	query := r.URL.Query()
	filter := model.IncidentFilter{UserID: userID}

	if raw := query.Get("from"); raw != "" {
		from, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			http.Error(w, "Некорректный from: нужен формат RFC 3339", http.StatusBadRequest)
			return
		}
		filter.From = from
	}

	if raw := query.Get("active"); raw != "" {
		active, err := strconv.ParseBool(raw)
		if err != nil {
			http.Error(w, "Некорректный active", http.StatusBadRequest)
			return
		}
		filter.ActiveOnly = active
	}

	limit, err := parsePositiveInt(query.Get("limit"), 0)
	if err != nil {
		http.Error(w, "Некорректный limit", http.StatusBadRequest)
		return
	}
	filter.Limit = limit

	incidents, err := h.service.Incidents(r.Context(), filter)
	if err != nil {
		http.Error(w, "Не удалось получить инциденты", http.StatusInternalServerError)
		return
	}

	response := make([]dto.IncidentResponse, 0, len(incidents))
	for _, incident := range incidents {
		response = append(response, dto.IncidentResponse{
			ID:           incident.ID,
			SiteID:       incident.SiteID,
			SiteName:     incident.SiteName,
			SiteURL:      incident.SiteURL,
			StartedAt:    incident.StartedAt,
			EndedAt:      incident.EndedAt,
			FailedChecks: incident.FailedChecks,
			LastError:    toCheckResultResponse(incident.LastError),
		})
	}

	writeJSON(w, response)
}
