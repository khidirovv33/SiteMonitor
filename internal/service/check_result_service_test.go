package service

import (
	"context"
	"errors"
	"testing"

	"sitemonitor/internal/model"
)

type MockCheckResultRepository struct {
	result  *model.CheckResult
	results []model.CheckResult
	err     error
}

func (m *MockCheckResultRepository) Create(ctx context.Context, result *model.CheckResult) error {
	m.result = result
	return m.err
}

func (m *MockCheckResultRepository) GetBySiteID(ctx context.Context, siteID int) ([]model.CheckResult, error) {
	return m.results, m.err
}

func (m *MockCheckResultRepository) GetByID(ctx context.Context, id int) (*model.CheckResult, error) {
	return m.result, m.err
}

func (m *MockCheckResultRepository) Search(ctx context.Context, filter model.CheckResultFilter) ([]model.CheckResult, error) {
	return m.results, m.err
}

func (m *MockCheckResultRepository) Count(ctx context.Context, filter model.CheckResultFilter) (model.CheckResultCounts, error) {
	return model.CheckResultCounts{}, m.err
}

func TestCheckResultService_Create(t *testing.T) {
	repo := &MockCheckResultRepository{}
	service := NewCheckResultService(repo)

	result := &model.CheckResult{
		ID:     1,
		SiteID: 10,
	}

	err := service.Create(context.Background(), result)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if repo.result != result {
		t.Error("репозиторий не получил результат проверки")
	}
}

func TestCheckResultService_Create_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockCheckResultRepository{
		err: expectedErr,
	}
	service := NewCheckResultService(repo)

	result := &model.CheckResult{
		ID:     1,
		SiteID: 10,
	}

	err := service.Create(context.Background(), result)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func TestCheckResultService_GetBySiteID(t *testing.T) {
	repo := &MockCheckResultRepository{
		results: []model.CheckResult{
			{ID: 1, SiteID: 10},
			{ID: 2, SiteID: 10},
		},
	}

	service := NewCheckResultService(repo)

	results, err := service.GetBySiteID(context.Background(), 10)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("ожидали 2 результата, получили: %d", len(results))
	}

	if results[0].SiteID != 10 {
		t.Errorf("ожидали SiteID 10, получили: %d", results[0].SiteID)
	}
}

func TestCheckResultService_GetBySiteID_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockCheckResultRepository{
		err: expectedErr,
	}

	service := NewCheckResultService(repo)

	_, err := service.GetBySiteID(context.Background(), 10)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func TestCheckResultService_GetByID(t *testing.T) {
	repo := &MockCheckResultRepository{
		result: &model.CheckResult{
			ID:     1,
			SiteID: 10,
		},
	}

	service := NewCheckResultService(repo)

	result, err := service.GetByID(context.Background(), 1)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if result.ID != 1 {
		t.Errorf("ожидали ID 1, получили: %d", result.ID)
	}

	if result.SiteID != 10 {
		t.Errorf("ожидали SiteID 10, получили: %d", result.SiteID)
	}
}

func TestCheckResultService_GetByID_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockCheckResultRepository{
		err: expectedErr,
	}

	service := NewCheckResultService(repo)

	_, err := service.GetByID(context.Background(), 1)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func (m *MockCheckResultRepository) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.CheckResult, error) {
	return m.results, m.err
}
