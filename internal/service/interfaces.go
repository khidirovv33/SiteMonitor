package service

import (
	"context"
	"sitemonitor/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id int64) error
}

type SiteRepository interface {
	Create(ctx context.Context, site *model.Site) error
	GetByID(ctx context.Context, id int) (*model.Site, error)
	GetAllByUserID(ctx context.Context, userID int) ([]model.Site, error)
	GetAllSites(ctx context.Context) ([]model.Site, error)
	Update(ctx context.Context, site *model.Site) error
	UpdateAvailability(ctx context.Context, siteID int, isAvailable bool) error
	Delete(ctx context.Context, id int) error
}

type CheckResultRepository interface {
	Create(ctx context.Context, result *model.CheckResult) error
	GetBySiteID(ctx context.Context, siteID int) ([]model.CheckResult, error)
	GetByID(ctx context.Context, id int) (*model.CheckResult, error)
	GetAllByUserID(ctx context.Context, userID int64) ([]model.CheckResult, error)
	Search(ctx context.Context, filter model.CheckResultFilter) ([]model.CheckResult, error)
	Count(ctx context.Context, filter model.CheckResultFilter) (model.CheckResultCounts, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, notification *model.Notification) error
	GetAllByUserID(ctx context.Context, userID int64) ([]model.Notification, error)
}

type UserSettingsRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*model.UserSettings, error)
	Update(ctx context.Context, settings *model.UserSettings) error
}
