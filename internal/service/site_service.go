package service

import (
	"context"
	"strings"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type SiteService struct {
	repository SiteRepository
}

func NewSiteService(repo SiteRepository) *SiteService {
	return &SiteService{
		repository: repo,
	}
}

func (s *SiteService) Create(ctx context.Context, site *model.Site) error {
	return s.repository.Create(ctx, site)
}

func (s *SiteService) GetByID(ctx context.Context, id int) (*model.Site, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *SiteService) Delete(ctx context.Context, id int) error {
	return s.repository.Delete(ctx, id)
}

func (s *SiteService) Update(ctx context.Context, site *model.Site, request model.UpdateSiteRequest) error {

	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)

		if name == "" {
			return apperrors.ErrEmptySiteName
		}

		site.Name = name
	}

	if request.URL != nil {
		url := strings.TrimSpace(*request.URL)
		if url == "" {
			return apperrors.ErrEmptySiteURL
		}
		site.URL = url
	}

	return s.repository.Update(ctx, site)
}

func (s *SiteService) GetAllByUserID(ctx context.Context, userID int) ([]model.Site, error) {
	return s.repository.GetAllByUserID(ctx, userID)
}

func (s *SiteService) GetAllSites(ctx context.Context) ([]model.Site, error) {
	return s.repository.GetAllSites(ctx)
}

func (s *SiteService) UpdateAvailability(
	ctx context.Context,
	siteID int,
	isAvailable bool,
) error {
	return s.repository.UpdateAvailability(ctx, siteID, isAvailable)
}
