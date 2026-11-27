package service

import (
	"context"

	"sitemonitor/internal/model"
)

type NotificationService struct {
	repository NotificationRepository
}

func NewNotificationService(r NotificationRepository) *NotificationService {
	return &NotificationService{
		repository: r,
	}
}

func (s *NotificationService) Create(
	ctx context.Context,
	notification *model.Notification,
) error {
	return s.repository.Create(ctx, notification)
}

func (s *NotificationService) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.Notification, error) {
	return s.repository.GetAllByUserID(ctx, userID)
}
