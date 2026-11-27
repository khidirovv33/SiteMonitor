package service

import (
	"context"
	"errors"
	"testing"

	"sitemonitor/internal/model"
)

type MockNotificationRepository struct {
	notification  *model.Notification
	notifications []model.Notification
	err           error
}

func (m *MockNotificationRepository) Create(
	ctx context.Context,
	notification *model.Notification,
) error {
	m.notification = notification
	return m.err
}

func (m *MockNotificationRepository) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.Notification, error) {
	return m.notifications, m.err
}

func TestNotificationService_Create(t *testing.T) {
	repo := &MockNotificationRepository{}
	service := NewNotificationService(repo)

	notification := &model.Notification{}

	err := service.Create(context.Background(), notification)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if repo.notification != notification {
		t.Error("репозиторий не получил уведомление")
	}
}

func TestNotificationService_Create_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockNotificationRepository{
		err: expectedErr,
	}

	service := NewNotificationService(repo)

	notification := &model.Notification{}

	err := service.Create(context.Background(), notification)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func TestNotificationService_GetAllByUserID(t *testing.T) {
	repo := &MockNotificationRepository{
		notifications: []model.Notification{
			{},
			{},
		},
	}

	service := NewNotificationService(repo)

	notifications, err := service.GetAllByUserID(
		context.Background(),
		10,
	)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if len(notifications) != 2 {
		t.Fatalf("ожидали 2 уведомления, получили: %d", len(notifications))
	}
}

func TestNotificationService_GetAllByUserID_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockNotificationRepository{
		err: expectedErr,
	}

	service := NewNotificationService(repo)

	_, err := service.GetAllByUserID(
		context.Background(),
		10,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}
