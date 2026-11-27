package service

import (
	"context"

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