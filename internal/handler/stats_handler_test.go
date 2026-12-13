package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type statsServiceMock struct {
	sites     []model.SiteWithChecks
	overview  *model.Overview
	incidents []model.Incident
	err       error

	gotRecent int
	gotRange  string
	gotFilter model.IncidentFilter
}

func (m *statsServiceMock) SitesWithRecentChecks(ctx context.Context, userID int64, limit int) ([]model.SiteWithChecks, error) {
	m.gotRecent = limit
	return m.sites, m.err
}

func (m *statsServiceMock) Overview(ctx context.Context, userID int64, rangeName string) (*model.Overview, error) {
	m.gotRange = rangeName
	return m.overview, m.err
}

func (m *statsServiceMock) Incidents(ctx context.Context, filter model.IncidentFilter) ([]model.Incident, error) {
	m.gotFilter = filter
	return m.incidents, m.err
}

func TestStatsHandler_Sites(t *testing.T) {
	service := &statsServiceMock{
		sites: []model.SiteWithChecks{
			{
				Site: model.Site{ID: 1, UserID: 10, Name: "Shop", URL: "https://shop.example"},
				Recent: []model.CheckResult{{
					ID: 7, SiteID: 1, SiteName: "Shop", SiteURL: "https://shop.example",
					StatusCode: sql.NullInt64{Int64: 200, Valid: true}, ResponseTimeMS: 90,
				}},
			},
			{Site: model.Site{ID: 2, UserID: 10, Name: "New"}, Recent: []model.CheckResult{}},
		},
	}

	recorder := httptest.NewRecorder()
	NewStatsHandler(service).Sites(recorder, historyRequest("/stats/sites?recent=26", 10))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", recorder.Code)
	}
	if service.gotRecent != 26 {
		t.Errorf("ожидали recent=26, получили %d", service.gotRecent)
	}

	var body []struct {
		Site struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"site"`
		Recent []struct {
			ID         int64  `json:"id"`
			SiteName   string `json:"site_name"`
			StatusCode *int64 `json:"status_code"`
		} `json:"recent"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if len(body) != 2 || body[0].Site.Name != "Shop" || len(body[0].Recent) != 1 ||
		body[0].Recent[0].SiteName != "Shop" || *body[0].Recent[0].StatusCode != 200 {
		t.Errorf("неверный ответ: %s", recorder.Body.String())
	}
	if body[1].Recent == nil {
		t.Error("пустой список проверок должен быть [], а не null")
	}
}

func TestStatsHandler_Overview(t *testing.T) {
	uptime := 99.5
	response := int64(386)
	service := &statsServiceMock{
		overview: &model.Overview{
			UptimeNow:     &uptime,
			ResponseNow:   &response,
			BucketSeconds: 3600,
			Chart: []model.ChartBucket{
				{Start: time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC), AvgResponseMS: &response},
				{Start: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)},
			},
		},
	}

	recorder := httptest.NewRecorder()
	NewStatsHandler(service).Overview(recorder, historyRequest("/stats/overview", 10))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", recorder.Code)
	}
	if service.gotRange != "24h" {
		t.Errorf("период по умолчанию должен быть 24h, получили %q", service.gotRange)
	}

	want := `{"uptime":{"current":99.5,"previous":null},"response":{"current":386,"previous":null},` +
		`"bucket_seconds":3600,"chart":[{"time":"2026-12-13T09:00:00Z","avg_response_ms":386},` +
		`{"time":"2026-12-13T10:00:00Z","avg_response_ms":null}]}` + "\n"
	if recorder.Body.String() != want {
		t.Errorf("неверный ответ:\n%s\nожидали:\n%s", recorder.Body.String(), want)
	}
}

func TestStatsHandler_Overview_Errors(t *testing.T) {
	cases := map[error]int{
		apperrors.ErrInvalidInput: http.StatusBadRequest,
		errors.New("db down"):     http.StatusInternalServerError,
	}
	for serviceErr, want := range cases {
		recorder := httptest.NewRecorder()
		NewStatsHandler(&statsServiceMock{err: serviceErr}).Overview(recorder, historyRequest("/stats/overview?range=1y", 10))
		if recorder.Code != want {
			t.Errorf("%v: ожидали %d, получили %d", serviceErr, want, recorder.Code)
		}
	}
}

func TestStatsHandler_Incidents(t *testing.T) {
	ended := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	service := &statsServiceMock{
		incidents: []model.Incident{
			{
				ID: 5, SiteID: 1, SiteName: "Shop", SiteURL: "https://shop.example",
				StartedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC), EndedAt: &ended, FailedChecks: 3,
				LastError: model.CheckResult{ID: 9, ErrorMessage: sql.NullString{String: "timeout", Valid: true}},
			},
			{ID: 6, SiteID: 2, StartedAt: ended},
		},
	}

	recorder := httptest.NewRecorder()
	NewStatsHandler(service).Incidents(recorder, historyRequest("/incidents?from=2026-10-14T00:00:00Z&active=true&limit=5", 10))

	if recorder.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d: %s", recorder.Code, recorder.Body.String())
	}

	f := service.gotFilter
	if f.UserID != 10 || !f.ActiveOnly || f.Limit != 5 || !f.From.Equal(time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("неверный фильтр: %+v", f)
	}

	var body []struct {
		ID           int64      `json:"id"`
		EndedAt      *time.Time `json:"ended_at"`
		FailedChecks int        `json:"failed_checks"`
		LastError    struct {
			ErrorMessage *string `json:"error_message"`
		} `json:"last_error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if len(body) != 2 || body[0].FailedChecks != 3 || body[0].EndedAt == nil ||
		*body[0].LastError.ErrorMessage != "timeout" || body[1].EndedAt != nil {
		t.Errorf("неверный ответ: %s", recorder.Body.String())
	}
}

func TestStatsHandler_BadRequests(t *testing.T) {
	handler := NewStatsHandler(&statsServiceMock{})
	cases := []struct {
		target string
		call   func(http.ResponseWriter, *http.Request)
	}{
		{"/stats/sites?recent=abc", handler.Sites},
		{"/incidents?from=yesterday", handler.Incidents},
		{"/incidents?active=maybe", handler.Incidents},
		{"/incidents?limit=0", handler.Incidents},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		tc.call(recorder, historyRequest(tc.target, 10))
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: ожидали 400, получили %d", tc.target, recorder.Code)
		}
	}
}

func TestStatsHandler_Unauthorized(t *testing.T) {
	handler := NewStatsHandler(&statsServiceMock{})
	for _, call := range []func(http.ResponseWriter, *http.Request){handler.Sites, handler.Overview, handler.Incidents} {
		recorder := httptest.NewRecorder()
		call(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("ожидали 401, получили %d", recorder.Code)
		}
	}
}
