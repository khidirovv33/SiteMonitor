package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/dto"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/model"
)

// historyServiceMock запоминает фильтр и отдаёт заданный ответ.
type historyServiceMock struct {
	mockCheckResultService

	page     *model.CheckResultPage
	export   []model.CheckResult
	err      error
	filter   model.CheckResultFilter
	gotPage  int
	gotSize  int
	searched bool
}

func (m *historyServiceMock) Search(
	ctx context.Context,
	filter model.CheckResultFilter,
	page, pageSize int,
) (*model.CheckResultPage, error) {
	m.searched = true
	m.filter, m.gotPage, m.gotSize = filter, page, pageSize
	return m.page, m.err
}

func (m *historyServiceMock) Export(
	ctx context.Context,
	filter model.CheckResultFilter,
) ([]model.CheckResult, error) {
	m.filter = filter
	return m.export, m.err
}

func historyRequest(target string, userID int64) *http.Request {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	return req.WithContext(middleware.SetUserID(req.Context(), userID))
}

func TestCheckResultHandler_Search_ParsesFilters(t *testing.T) {
	checkedAt := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	service := &historyServiceMock{
		page: &model.CheckResultPage{
			Items: []model.CheckResult{{
				ID:             5,
				SiteID:         3,
				SiteName:       "Shop",
				SiteURL:        "https://shop.example",
				StatusCode:     sql.NullInt64{Int64: 503, Valid: true},
				ResponseTimeMS: 120,
				CheckedAt:      checkedAt,
			}},
			Total:    41,
			Page:     3,
			PageSize: 20,
			Counts:   model.CheckResultCounts{All: 100, Success: 59, Failed: 41},
		},
	}
	handler := NewCheckResultHandler(service, &mockSiteService{})

	recorder := httptest.NewRecorder()
	handler.Search(recorder, historyRequest(
		"/check-results/search?site_id=3&result=failed&q=+shop+&from=2026-12-06T10:00:00Z&page=3&page_size=20",
		10,
	))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d: %s", recorder.Code, recorder.Body.String())
	}

	f := service.filter
	wantFrom := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if f.UserID != 10 || f.SiteID != 3 || f.Outcome != model.CheckOutcomeFailed ||
		f.Search != "shop" || !f.From.Equal(wantFrom) {
		t.Errorf("неверный фильтр: %+v", f)
	}
	if service.gotPage != 3 || service.gotSize != 20 {
		t.Errorf("ожидали page=3 page_size=20, получили %d/%d", service.gotPage, service.gotSize)
	}

	var body dto.CheckResultPageResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.Total != 41 || body.Counts.Failed != 41 || len(body.Items) != 1 {
		t.Errorf("неверный ответ: %+v", body)
	}
	if item := body.Items[0]; item.SiteName != "Shop" || item.StatusCode == nil || *item.StatusCode != 503 ||
		item.ErrorMessage != nil {
		t.Errorf("неверная строка: %+v", item)
	}
}

func TestCheckResultHandler_Search_Defaults(t *testing.T) {
	service := &historyServiceMock{page: &model.CheckResultPage{Items: []model.CheckResult{}}}
	handler := NewCheckResultHandler(service, &mockSiteService{})

	recorder := httptest.NewRecorder()
	handler.Search(recorder, historyRequest("/check-results/search?result=all", 10))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", recorder.Code)
	}
	if service.filter.Outcome != model.CheckOutcomeAll || service.gotPage != 1 || service.gotSize != 0 {
		t.Errorf("неверные значения по умолчанию: %+v page=%d size=%d", service.filter, service.gotPage, service.gotSize)
	}
	if !strings.Contains(recorder.Body.String(), `"items":[]`) {
		t.Errorf("пустой список должен быть [], а не null: %s", recorder.Body.String())
	}
}

func TestCheckResultHandler_Search_BadRequest(t *testing.T) {
	targets := []string{
		"/check-results/search?site_id=abc",
		"/check-results/search?site_id=-1",
		"/check-results/search?result=maybe",
		"/check-results/search?from=yesterday",
		"/check-results/search?page=0",
		"/check-results/search?page_size=x",
		"/check-results/search?q=" + strings.Repeat("a", maxSearchLength+1),
	}

	for _, target := range targets {
		service := &historyServiceMock{}
		handler := NewCheckResultHandler(service, &mockSiteService{})

		recorder := httptest.NewRecorder()
		handler.Search(recorder, historyRequest(target, 10))

		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: ожидали 400, получили %d", target, recorder.Code)
		}
		if service.searched {
			t.Errorf("%s: сервис не должен вызываться", target)
		}
	}
}

func TestCheckResultHandler_Search_Unauthorized(t *testing.T) {
	handler := NewCheckResultHandler(&historyServiceMock{}, &mockSiteService{})

	recorder := httptest.NewRecorder()
	handler.Search(recorder, httptest.NewRequest(http.MethodGet, "/check-results/search", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("ожидали 401, получили %d", recorder.Code)
	}
}

func TestCheckResultHandler_Search_ServiceErrors(t *testing.T) {
	cases := map[error]int{
		apperrors.ErrInvalidInput: http.StatusBadRequest,
		errors.New("db is down"):  http.StatusInternalServerError,
	}

	for serviceErr, want := range cases {
		handler := NewCheckResultHandler(&historyServiceMock{err: serviceErr}, &mockSiteService{})

		recorder := httptest.NewRecorder()
		handler.Search(recorder, historyRequest("/check-results/search", 10))

		if recorder.Code != want {
			t.Errorf("%v: ожидали %d, получили %d", serviceErr, want, recorder.Code)
		}
	}
}

func TestCheckResultHandler_Export_WritesCSV(t *testing.T) {
	service := &historyServiceMock{
		export: []model.CheckResult{
			{
				SiteName:       "Blog, main",
				SiteURL:        "https://blog.example",
				StatusCode:     sql.NullInt64{Int64: 200, Valid: true},
				ResponseTimeMS: 150,
				CheckedAt:      time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
			},
			{
				SiteName:       "Shop",
				SiteURL:        "https://shop.example",
				ResponseTimeMS: 5000,
				ErrorMessage:   sql.NullString{String: "timeout", Valid: true},
				CheckedAt:      time.Date(2026, 12, 13, 11, 0, 0, 0, time.UTC),
			},
		},
	}
	handler := NewCheckResultHandler(service, &mockSiteService{})

	recorder := httptest.NewRecorder()
	handler.Export(recorder, historyRequest("/check-results/export?result=failed", 10))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", recorder.Code)
	}
	if ct := recorder.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("ожидали text/csv, получили %q", ct)
	}
	if service.filter.Outcome != model.CheckOutcomeFailed {
		t.Errorf("фильтр не передан в сервис: %+v", service.filter)
	}

	body := strings.TrimPrefix(recorder.Body.String(), "\xEF\xBB\xBF")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	want := []string{
		"Website,URL,Result,HTTP code,Response time (ms),Error,Checked at",
		`"Blog, main",https://blog.example,Success,200,150,,2026-12-13T10:00:00Z`,
		"Shop,https://shop.example,Failed,,5000,timeout,2026-12-13T11:00:00Z",
	}
	if len(lines) != len(want) {
		t.Fatalf("ожидали %d строк, получили %d:\n%s", len(want), len(lines), body)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("строка %d:\nожидали %s\nполучили %s", i, want[i], lines[i])
		}
	}
}
