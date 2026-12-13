package service

import (
	"context"
	"fmt"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type CheckResultService struct {
	repository CheckResultRepository
}

func NewCheckResultService(repo CheckResultRepository) *CheckResultService {
	return &CheckResultService{
		repository: repo,
	}
}

func (s *CheckResultService) Create(ctx context.Context, result *model.CheckResult) error {
	return s.repository.Create(ctx, result)
}

func (s *CheckResultService) GetBySiteID(ctx context.Context, siteID int) ([]model.CheckResult, error) {
	return s.repository.GetBySiteID(ctx, siteID)
}

func (s *CheckResultService) GetByID(ctx context.Context, id int) (*model.CheckResult, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *CheckResultService) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.CheckResult, error) {
	return s.repository.GetAllByUserID(ctx, userID)
}

const (
	DefaultHistoryPageSize = 20
	MaxHistoryPageSize     = 100
	// MaxHistoryExportRows ограничивает размер выгрузки CSV.
	MaxHistoryExportRows = 50000
)

// Search возвращает страницу истории пользователя.
// Номер страницы начинается с 1; размер страницы приводится к 1..MaxHistoryPageSize.
func (s *CheckResultService) Search(
	ctx context.Context,
	filter model.CheckResultFilter,
	page int,
	pageSize int,
) (*model.CheckResultPage, error) {
	if !filter.Outcome.Valid() {
		return nil, fmt.Errorf("%w: result=%q", apperrors.ErrInvalidInput, filter.Outcome)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = DefaultHistoryPageSize
	}
	if pageSize > MaxHistoryPageSize {
		pageSize = MaxHistoryPageSize
	}

	counts, err := s.repository.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	result := &model.CheckResultPage{
		Items:    []model.CheckResult{},
		Total:    counts.Total(filter.Outcome),
		Page:     page,
		PageSize: pageSize,
		Counts:   counts,
	}

	// Страница за пределами выборки — пустой список без запроса к БД.
	offset := (page - 1) * pageSize
	if offset >= result.Total {
		return result, nil
	}

	filter.Limit = pageSize
	filter.Offset = offset

	items, err := s.repository.Search(ctx, filter)
	if err != nil {
		return nil, err
	}
	result.Items = items

	return result, nil
}

// Export возвращает все проверки по фильтру (не больше MaxHistoryExportRows).
func (s *CheckResultService) Export(
	ctx context.Context,
	filter model.CheckResultFilter,
) ([]model.CheckResult, error) {
	if !filter.Outcome.Valid() {
		return nil, fmt.Errorf("%w: result=%q", apperrors.ErrInvalidInput, filter.Outcome)
	}

	filter.Limit = MaxHistoryExportRows
	filter.Offset = 0

	return s.repository.Search(ctx, filter)
}
