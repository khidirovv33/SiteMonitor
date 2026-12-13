package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/model"
)

const maxSearchLength = 200

// parseHistoryFilter читает фильтры истории из query-параметров:
// site_id, result (success|failed), q, from (RFC 3339).
func parseHistoryFilter(r *http.Request, userID int64) (model.CheckResultFilter, error) {
	query := r.URL.Query()
	filter := model.CheckResultFilter{UserID: userID}

	if raw := query.Get("site_id"); raw != "" {
		siteID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || siteID <= 0 {
			return filter, fmt.Errorf("некорректный site_id")
		}
		filter.SiteID = siteID
	}

	switch outcome := model.CheckOutcome(query.Get("result")); outcome {
	case "all":
		filter.Outcome = model.CheckOutcomeAll
	default:
		if !outcome.Valid() {
			return filter, fmt.Errorf("некорректный result: допустимо success или failed")
		}
		filter.Outcome = outcome
	}

	search := strings.TrimSpace(query.Get("q"))
	if len([]rune(search)) > maxSearchLength {
		return filter, fmt.Errorf("слишком длинная строка поиска")
	}
	filter.Search = search

	if raw := query.Get("from"); raw != "" {
		from, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return filter, fmt.Errorf("некорректный from: нужен формат RFC 3339")
		}
		filter.From = from
	}

	return filter, nil
}

// parsePositiveInt возвращает fallback для пустого значения.
func parsePositiveInt(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("ожидалось положительное число")
	}
	return value, nil
}

func toCheckResultResponse(result model.CheckResult) dto.CheckResultResponse {
	response := dto.CheckResultResponse{
		ID:             result.ID,
		SiteID:         result.SiteID,
		SiteName:       result.SiteName,
		SiteURL:        result.SiteURL,
		ResponseTimeMS: result.ResponseTimeMS,
		CheckedAt:      result.CheckedAt,
	}
	if result.StatusCode.Valid {
		code := result.StatusCode.Int64
		response.StatusCode = &code
	}
	if result.ErrorMessage.Valid {
		message := result.ErrorMessage.String
		response.ErrorMessage = &message
	}
	return response
}

// Search — GET /check-results/search: страница истории с фильтрами.
// Параметры: site_id, result, q, from, page (с 1), page_size (до 100).
func (h *CheckResultHandler) Search(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	filter, err := parseHistoryFilter(r, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	page, err := parsePositiveInt(r.URL.Query().Get("page"), 1)
	if err != nil {
		http.Error(w, "Некорректный page", http.StatusBadRequest)
		return
	}

	pageSize, err := parsePositiveInt(r.URL.Query().Get("page_size"), 0)
	if err != nil {
		http.Error(w, "Некорректный page_size", http.StatusBadRequest)
		return
	}

	result, err := h.service.Search(r.Context(), filter, page, pageSize)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Не удалось получить историю проверок", http.StatusInternalServerError)
		return
	}

	items := make([]dto.CheckResultResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, toCheckResultResponse(item))
	}

	response := dto.CheckResultPageResponse{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
		Counts: dto.CheckResultCountsResponse{
			All:     result.Counts.All,
			Success: result.Counts.Success,
			Failed:  result.Counts.Failed,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// Export — GET /check-results/export: история по тем же фильтрам в CSV.
func (h *CheckResultHandler) Export(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Не удалось получить user_id", http.StatusUnauthorized)
		return
	}

	filter, err := parseHistoryFilter(r, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	results, err := h.service.Export(r.Context(), filter)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Не удалось выгрузить историю проверок", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="sitemonitor-history.csv"`)
	w.WriteHeader(http.StatusOK)

	// BOM, чтобы Excel правильно открыл UTF-8.
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Website", "URL", "Result", "HTTP code", "Response time (ms)", "Error", "Checked at"})

	for _, result := range results {
		outcome := "Failed"
		if result.Successful() {
			outcome = "Success"
		}

		statusCode := ""
		if result.StatusCode.Valid {
			statusCode = strconv.FormatInt(result.StatusCode.Int64, 10)
		}

		_ = writer.Write([]string{
			result.SiteName,
			result.SiteURL,
			outcome,
			statusCode,
			strconv.FormatInt(result.ResponseTimeMS, 10),
			result.ErrorMessage.String,
			result.CheckedAt.UTC().Format(time.RFC3339),
		})
	}

	writer.Flush()
}
