package service

import (
	"context"
	"errors"
	"testing"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

// searchRepoMock запоминает фильтры, с которыми его вызвали.
type searchRepoMock struct {
	MockCheckResultRepository

	counts       model.CheckResultCounts
	items        []model.CheckResult
	countErr     error
	searchErr    error
	searchCalled bool
	searchFilter model.CheckResultFilter
}

func (m *searchRepoMock) Count(ctx context.Context, filter model.CheckResultFilter) (model.CheckResultCounts, error) {
	return m.counts, m.countErr
}

func (m *searchRepoMock) Search(ctx context.Context, filter model.CheckResultFilter) ([]model.CheckResult, error) {
	m.searchCalled = true
	m.searchFilter = filter
	return m.items, m.searchErr
}

func TestCheckResultService_Search_PagesAndTotals(t *testing.T) {
	repo := &searchRepoMock{
		counts: model.CheckResultCounts{All: 45, Success: 40, Failed: 5},
		items:  []model.CheckResult{{ID: 1}, {ID: 2}},
	}
	service := NewCheckResultService(repo)

	page, err := service.Search(context.Background(), model.CheckResultFilter{UserID: 7}, 2, 20)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.searchFilter.Limit != 20 || repo.searchFilter.Offset != 20 {
		t.Errorf("ожидали LIMIT 20 OFFSET 20, получили %d/%d", repo.searchFilter.Limit, repo.searchFilter.Offset)
	}
	if repo.searchFilter.UserID != 7 {
		t.Errorf("фильтр должен сохранить user_id, получили %d", repo.searchFilter.UserID)
	}
	if page.Total != 45 || page.Page != 2 || page.PageSize != 20 || len(page.Items) != 2 {
		t.Errorf("неверная страница: %+v", page)
	}
}

func TestCheckResultService_Search_TotalFollowsOutcome(t *testing.T) {
	repo := &searchRepoMock{counts: model.CheckResultCounts{All: 45, Success: 40, Failed: 5}}
	service := NewCheckResultService(repo)

	page, err := service.Search(
		context.Background(),
		model.CheckResultFilter{Outcome: model.CheckOutcomeFailed},
		1,
		20,
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if page.Total != 5 {
		t.Errorf("для failed ожидали total 5, получили %d", page.Total)
	}
	if page.Counts.All != 45 {
		t.Errorf("счётчики не должны зависеть от фильтра итога, получили %+v", page.Counts)
	}
}

func TestCheckResultService_Search_NormalizesPaging(t *testing.T) {
	repo := &searchRepoMock{counts: model.CheckResultCounts{All: 500}}
	service := NewCheckResultService(repo)

	page, err := service.Search(context.Background(), model.CheckResultFilter{}, -3, 1000)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if page.Page != 1 || page.PageSize != MaxHistoryPageSize {
		t.Errorf("ожидали страницу 1 и размер %d, получили %d/%d", MaxHistoryPageSize, page.Page, page.PageSize)
	}

	page, _ = service.Search(context.Background(), model.CheckResultFilter{}, 1, 0)
	if page.PageSize != DefaultHistoryPageSize {
		t.Errorf("ожидали размер по умолчанию %d, получили %d", DefaultHistoryPageSize, page.PageSize)
	}
}

func TestCheckResultService_Search_PageOutOfRange(t *testing.T) {
	repo := &searchRepoMock{counts: model.CheckResultCounts{All: 10}}
	service := NewCheckResultService(repo)

	page, err := service.Search(context.Background(), model.CheckResultFilter{}, 5, 20)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.searchCalled {
		t.Error("для пустой страницы не нужен запрос строк")
	}
	if page.Items == nil || len(page.Items) != 0 || page.Total != 10 {
		t.Errorf("ожидали пустой список и total 10, получили %+v", page)
	}
}

func TestCheckResultService_Search_InvalidOutcome(t *testing.T) {
	service := NewCheckResultService(&searchRepoMock{})

	_, err := service.Search(context.Background(), model.CheckResultFilter{Outcome: "maybe"}, 1, 20)
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("ожидали ErrInvalidInput, получили %v", err)
	}
}

func TestCheckResultService_Search_RepositoryErrors(t *testing.T) {
	expected := errors.New("database error")

	service := NewCheckResultService(&searchRepoMock{countErr: expected})
	if _, err := service.Search(context.Background(), model.CheckResultFilter{}, 1, 20); !errors.Is(err, expected) {
		t.Errorf("ожидали ошибку подсчёта, получили %v", err)
	}

	service = NewCheckResultService(&searchRepoMock{
		counts:    model.CheckResultCounts{All: 3},
		searchErr: expected,
	})
	if _, err := service.Search(context.Background(), model.CheckResultFilter{}, 1, 20); !errors.Is(err, expected) {
		t.Errorf("ожидали ошибку выборки, получили %v", err)
	}
}

func TestCheckResultService_Export_UsesRowLimit(t *testing.T) {
	repo := &searchRepoMock{}
	service := NewCheckResultService(repo)

	if _, err := service.Export(context.Background(), model.CheckResultFilter{Limit: 5, Offset: 40}); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.searchFilter.Limit != MaxHistoryExportRows || repo.searchFilter.Offset != 0 {
		t.Errorf("ожидали LIMIT %d OFFSET 0, получили %d/%d",
			MaxHistoryExportRows, repo.searchFilter.Limit, repo.searchFilter.Offset)
	}
}
