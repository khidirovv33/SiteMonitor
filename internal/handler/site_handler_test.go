package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/middleware"
	"sitemonitor/internal/model"
)

type mockSiteService struct {
	createErr   error
	createdSite *model.Site

	getByIDSite *model.Site
	getByIDErr  error

	getAllSites  []model.Site
	getAllErr    error
	getAllUserID int
}

func (m *mockSiteService) Create(
	ctx context.Context,
	site *model.Site,
) error {
	m.createdSite = site
	return m.createErr
}

func (m *mockSiteService) GetByID(
	ctx context.Context,
	id int,
) (*model.Site, error) {
	return m.getByIDSite, m.getByIDErr
}

func (m *mockSiteService) GetAllByUserID(
	ctx context.Context,
	userID int,
) ([]model.Site, error) {
	m.getAllUserID = userID
	return m.getAllSites, m.getAllErr
}

func (m *mockSiteService) Update(
	ctx context.Context,
	site *model.Site,
	request model.UpdateSiteRequest,
) error {
	return nil
}

func (m *mockSiteService) Delete(
	ctx context.Context,
	id int,
) error {
	return nil
}

type mockCheckResultService struct{}

func (m *mockCheckResultService) Create(
	ctx context.Context,
	result *model.CheckResult,
) error {
	return nil
}

func (m *mockCheckResultService) GetBySiteID(
	ctx context.Context,
	siteID int,
) ([]model.CheckResult, error) {
	return nil, nil
}

func (m *mockCheckResultService) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.CheckResult, error) {
	return nil, nil
}

func (m *mockCheckResultService) Search(
	ctx context.Context,
	filter model.CheckResultFilter,
	page, pageSize int,
) (*model.CheckResultPage, error) {
	return &model.CheckResultPage{}, nil
}

func (m *mockCheckResultService) Export(
	ctx context.Context,
	filter model.CheckResultFilter,
) ([]model.CheckResult, error) {
	return nil, nil
}

// CREATE

func TestSiteHandler_Create_Success(t *testing.T) {
	mockService := &mockSiteService{}
	mockCheckService := &mockCheckResultService{}

	handler := NewSiteHandler(mockService, mockCheckService)

	requestBody := `{"name":"Google","url":"https://google.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/sites",
		strings.NewReader(requestBody),
	)

	ctx := middleware.SetUserID(req.Context(), 1)
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()

	handler.Create(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"ожидали статус %d, получили %d. Ответ: %s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	if mockService.createdSite == nil {
		t.Fatal("сервис не получил сайт")
	}

	if mockService.createdSite.Name != "Google" {
		t.Errorf(
			"ожидали имя Google, получили %s",
			mockService.createdSite.Name,
		)
	}

	if mockService.createdSite.URL != "https://google.com" {
		t.Errorf(
			"ожидали URL https://google.com, получили %s",
			mockService.createdSite.URL,
		)
	}

	if mockService.createdSite.UserID != 1 {
		t.Errorf(
			"ожидали UserID 1, получили %d",
			mockService.createdSite.UserID,
		)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf(
			"ожидали Content-Type application/json, получили %s",
			recorder.Header().Get("Content-Type"),
		)
	}

	var response map[string]interface{}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("не удалось прочитать JSON-ответ: %v", err)
	}

	if response["name"] != "Google" {
		t.Errorf("в ответе ожидали имя Google, получили %v", response["name"])
	}

	if response["url"] != "https://google.com" {
		t.Errorf("в ответе ожидали URL Google, получили %v", response["url"])
	}
}

func TestSiteHandler_Create_Unauthorized(t *testing.T) {
	mockService := &mockSiteService{}
	mockCheckService := &mockCheckResultService{}

	handler := NewSiteHandler(mockService, mockCheckService)

	requestBody := `{"name":"Google","url":"https://google.com"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/sites",
		strings.NewReader(requestBody),
	)

	recorder := httptest.NewRecorder()

	handler.Create(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"ожидали статус %d, получили %d. Ответ: %s",
			http.StatusUnauthorized,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	if mockService.createdSite != nil {
		t.Error("сервис не должен вызываться без авторизации")
	}
}

// GET BY ID

func TestSiteHandler_GetByID_Success(t *testing.T) {
	mockService := &mockSiteService{
		getByIDSite: &model.Site{
			ID:     1,
			UserID: 10,
			Name:   "Google",
			URL:    "https://google.com",
		},
	}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites/1", nil)
	req.SetPathValue("id", "1")
	req = req.WithContext(middleware.SetUserID(req.Context(), 10))

	recorder := httptest.NewRecorder()

	handler.GetByID(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидали 200, получили %d: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	var response map[string]interface{}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if response["name"] != "Google" {
		t.Errorf("ожидали Google, получили %v", response["name"])
	}
}

func TestSiteHandler_GetByID_NotFound(t *testing.T) {
	mockService := &mockSiteService{
		getByIDErr: apperrors.ErrSiteNotFound,
	}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites/1", nil)
	req.SetPathValue("id", "1")
	req = req.WithContext(middleware.SetUserID(req.Context(), 10))

	recorder := httptest.NewRecorder()

	handler.GetByID(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"ожидали 404, получили %d: %s",
			http.StatusNotFound,
			recorder.Body.String(),
		)
	}
}

func TestSiteHandler_GetByID_Forbidden(t *testing.T) {
	mockService := &mockSiteService{
		getByIDSite: &model.Site{
			ID:     1,
			UserID: 20,
			Name:   "Google",
			URL:    "https://google.com",
		},
	}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites/1", nil)
	req.SetPathValue("id", "1")
	req = req.WithContext(middleware.SetUserID(req.Context(), 10))

	recorder := httptest.NewRecorder()

	handler.GetByID(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"ожидали 403, получили %d: %s",
			http.StatusForbidden,
			recorder.Body.String(),
		)
	}
}

// GET ALL BY USER ID

func TestSiteHandler_GetAllByUserID_Success(t *testing.T) {
	mockService := &mockSiteService{
		getAllSites: []model.Site{
			{
				ID:     1,
				UserID: 10,
				Name:   "Google",
				URL:    "https://google.com",
			},
			{
				ID:     2,
				UserID: 10,
				Name:   "GitHub",
				URL:    "https://github.com",
			},
		},
	}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites", nil)
	req = req.WithContext(middleware.SetUserID(req.Context(), 10))

	recorder := httptest.NewRecorder()

	handler.GetAllByUserID(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"ожидали 200, получили %d: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	if mockService.getAllUserID != 10 {
		t.Errorf(
			"ожидали передачу userID 10, получили %d",
			mockService.getAllUserID,
		)
	}

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf(
			"ожидали Content-Type application/json, получили %s",
			recorder.Header().Get("Content-Type"),
		)
	}

	var response []map[string]interface{}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("не удалось прочитать JSON-ответ: %v", err)
	}

	if len(response) != 2 {
		t.Fatalf("ожидали 2 сайта, получили %d", len(response))
	}

	if response[0]["name"] != "Google" {
		t.Errorf("ожидали Google, получили %v", response[0]["name"])
	}

	if response[1]["name"] != "GitHub" {
		t.Errorf("ожидали GitHub, получили %v", response[1]["name"])
	}
}

func TestSiteHandler_GetAllByUserID_Unauthorized(t *testing.T) {
	mockService := &mockSiteService{}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites", nil)

	recorder := httptest.NewRecorder()

	handler.GetAllByUserID(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"ожидали 401, получили %d: %s",
			http.StatusUnauthorized,
			recorder.Body.String(),
		)
	}

	if mockService.getAllUserID != 0 {
		t.Error("сервис не должен вызываться без авторизации")
	}
}

func TestSiteHandler_GetAllByUserID_InternalServerError(t *testing.T) {
	mockService := &mockSiteService{
		getAllErr: errors.New("database error"),
	}

	handler := NewSiteHandler(mockService, &mockCheckResultService{})

	req := httptest.NewRequest(http.MethodGet, "/sites", nil)
	req = req.WithContext(middleware.SetUserID(req.Context(), 10))

	recorder := httptest.NewRecorder()

	handler.GetAllByUserID(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"ожидали 500, получили %d: %s",
			http.StatusInternalServerError,
			recorder.Body.String(),
		)
	}

	if mockService.getAllUserID != 10 {
		t.Errorf(
			"ожидали передачу userID 10, получили %d",
			mockService.getAllUserID,
		)
	}
}
