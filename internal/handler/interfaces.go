package handler

import (
	"context"

	"sitemonitor/internal/dto"
	"sitemonitor/internal/model"
)

type UserService interface {
	Create(ctx context.Context, input *model.RegisterInput) error
	Login(ctx context.Context, input *model.LoginInput) (*model.User, string, error)
}

type SiteService interface {
	Create(ctx context.Context, site *model.Site) error
	GetByID(ctx context.Context, id int) (*model.Site, error)
	GetAllByUserID(ctx context.Context, userID int) ([]model.Site, error)
	Update(ctx context.Context, site *model.Site, request model.UpdateSiteRequest) error
	Delete(ctx context.Context, id int) error
}

type CheckResultService interface {
	Create(ctx context.Context, result *model.CheckResult) error
	GetBySiteID(ctx context.Context, siteID int) ([]model.CheckResult, error)
	GetAllByUserID(ctx context.Context, userID int64) ([]model.CheckResult, error)
	Search(ctx context.Context, filter model.CheckResultFilter, page, pageSize int) (*model.CheckResultPage, error)
	Export(ctx context.Context, filter model.CheckResultFilter) ([]model.CheckResult, error)
}

type StatsService interface {
	SitesWithRecentChecks(ctx context.Context, userID int64, limit int) ([]model.SiteWithChecks, error)
	Overview(ctx context.Context, userID int64, rangeName string) (*model.Overview, error)
	Incidents(ctx context.Context, filter model.IncidentFilter) ([]model.Incident, error)
}

type NotificationService interface {
	GetAllByUserID(ctx context.Context, userID int64) ([]model.Notification, error)
}

type UserSettingsService interface {
	GetByUserID(ctx context.Context, userID int64) (*model.UserSettings, error)
	Update(ctx context.Context, userID int64, input *dto.UpdateSettingsRequest) (*model.UserSettings, error)
}
