package repository_test

import (
	"context"
	"testing"

	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

func TestNotificationRepository_Create(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewNotificationRepository(db)

	userID := createSiteTestUser(t, db)
	site := createSiteTestRecord(
		t, siteRepo, userID, "Google", "https://google.com",
	)

	notification := &model.Notification{
		UserID:  int64(userID),
		SiteID:  int64(site.ID),
		Message: "Сайт стал недоступен",
	}

	err := repo.Create(context.Background(), notification)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if notification.ID == 0 {
		t.Error("ID не должен быть равен 0")
	}

	if notification.IsRead {
		t.Error("Новое уведомление должно быть непрочитанным")
	}

	if notification.CreatedAt.IsZero() {
		t.Error("CreatedAt не должен быть пустым")
	}
}

func TestNotificationRepository_GetAllByUserID(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewNotificationRepository(db)

	userID := createSiteTestUser(t, db)
	site := createSiteTestRecord(
		t, siteRepo, userID, "Google", "https://google.com",
	)

	first := &model.Notification{
		UserID:  int64(userID),
		SiteID:  int64(site.ID),
		Message: "Первое уведомление",
	}

	second := &model.Notification{
		UserID:  int64(userID),
		SiteID:  int64(site.ID),
		Message: "Второе уведомление",
	}

	if err := repo.Create(context.Background(), first); err != nil {
		t.Fatalf("Create(first) error = %v", err)
	}

	if err := repo.Create(context.Background(), second); err != nil {
		t.Fatalf("Create(second) error = %v", err)
	}

	notifications, err := repo.GetAllByUserID(
		context.Background(),
		int64(userID),
	)
	if err != nil {
		t.Fatalf("GetAllByUserID() error = %v", err)
	}

	if len(notifications) != 2 {
		t.Fatalf("ожидалось 2 уведомления, получено %d", len(notifications))
	}

	if notifications[0].Message != "Второе уведомление" {
		t.Errorf("первое уведомление в списке = %q", notifications[0].Message)
	}

	if notifications[1].Message != "Первое уведомление" {
		t.Errorf("второе уведомление в списке = %q", notifications[1].Message)
	}
}

func TestNotificationRepository_GetAllByUserID_Empty(t *testing.T) {
	db := openTestDB(t)

	repo := repository.NewNotificationRepository(db)
	userID := createSiteTestUser(t, db)

	notifications, err := repo.GetAllByUserID(
		context.Background(),
		int64(userID),
	)
	if err != nil {
		t.Fatalf("GetAllByUserID() error = %v", err)
	}

	if len(notifications) != 0 {
		t.Errorf("ожидался пустой список, получено %d уведомлений", len(notifications))
	}
}

func TestNotificationRepository_GetAllByUserID_Isolation(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewNotificationRepository(db)

	firstUserID := createSiteTestUser(t, db)
	secondUserID := createSiteTestUser(t, db)

	firstSite := createSiteTestRecord(
		t, siteRepo, firstUserID, "Google", "https://google.com",
	)

	secondSite := createSiteTestRecord(
		t, siteRepo, secondUserID, "YouTube", "https://youtube.com",
	)

	firstNotification := &model.Notification{
		UserID:  int64(firstUserID),
		SiteID:  int64(firstSite.ID),
		Message: "Уведомление первого пользователя",
	}

	secondNotification := &model.Notification{
		UserID:  int64(secondUserID),
		SiteID:  int64(secondSite.ID),
		Message: "Уведомление второго пользователя",
	}

	if err := repo.Create(context.Background(), firstNotification); err != nil {
		t.Fatalf("Create(first) error = %v", err)
	}

	if err := repo.Create(context.Background(), secondNotification); err != nil {
		t.Fatalf("Create(second) error = %v", err)
	}

	notifications, err := repo.GetAllByUserID(
		context.Background(),
		int64(firstUserID),
	)
	if err != nil {
		t.Fatalf("GetAllByUserID() error = %v", err)
	}

	if len(notifications) != 1 {
		t.Fatalf("ожидалось 1 уведомление, получено %d", len(notifications))
	}

	if notifications[0].UserID != int64(firstUserID) {
		t.Errorf("получено уведомление другого пользователя")
	}

	if notifications[0].Message != "Уведомление первого пользователя" {
		t.Errorf("получено неожиданное уведомление: %q", notifications[0].Message)
	}
}
