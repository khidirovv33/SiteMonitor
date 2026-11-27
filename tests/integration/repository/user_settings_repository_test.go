package repository_test

import (
	"context"
	"database/sql"
	"testing"

	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

func createSettingsTestUser(t *testing.T, db *sql.DB) int64 {
	t.Helper()

	var userID int64

	err := db.QueryRowContext(
		context.Background(),
		`
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id;
		`,
		testEmail(t),
		"test-hash",
	).Scan(&userID)

	if err != nil {
		t.Fatalf("ошибка создания тестового пользователя: %v", err)
	}

	t.Cleanup(func() {
		_, err := db.ExecContext(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			userID,
		)
		if err != nil {
			t.Errorf("ошибка удаления тестового пользователя: %v", err)
		}
	})

	return userID
}

func TestUserSettingsRepository_GetByUserID_Defaults(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserSettingsRepository(db)
	userID := createSettingsTestUser(t, db)

	settings, err := repo.GetByUserID(context.Background(), userID)
	if err != nil {
		t.Fatalf("ошибка получения настроек: %v", err)
	}

	if settings.UserID != userID {
		t.Errorf("ожидали UserID %d, получили %d", userID, settings.UserID)
	}

	if settings.CheckIntervalMinutes != 5 {
		t.Errorf("ожидали интервал 5, получили %d", settings.CheckIntervalMinutes)
	}

	if settings.RequestTimeoutSeconds != 10 {
		t.Errorf("ожидали тайм-аут 10, получили %d", settings.RequestTimeoutSeconds)
	}

	if !settings.NotificationsEnabled {
		t.Error("ожидали включённые уведомления по умолчанию")
	}

	if settings.ID == 0 {
		t.Error("ожидали автоматически созданный ID")
	}
}

func TestUserSettingsRepository_GetByUserID_NoDuplicate(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserSettingsRepository(db)
	userID := createSettingsTestUser(t, db)

	first, err := repo.GetByUserID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}

	second, err := repo.GetByUserID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}

	if first.ID != second.ID {
		t.Errorf("создалась дублирующая запись: ID %d и %d", first.ID, second.ID)
	}
}

func TestUserSettingsRepository_Update(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserSettingsRepository(db)
	userID := createSettingsTestUser(t, db)

	_, err := repo.GetByUserID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}

	settings := &model.UserSettings{
		UserID:                userID,
		CheckIntervalMinutes:  15,
		RequestTimeoutSeconds: 20,
		NotificationsEnabled:  false,
	}

	if err := repo.Update(context.Background(), settings); err != nil {
		t.Fatalf("ошибка обновления настроек: %v", err)
	}

	updated, err := repo.GetByUserID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.CheckIntervalMinutes != 15 {
		t.Errorf("ожидали интервал 15, получили %d", updated.CheckIntervalMinutes)
	}

	if updated.RequestTimeoutSeconds != 20 {
		t.Errorf("ожидали тайм-аут 20, получили %d", updated.RequestTimeoutSeconds)
	}

	if updated.NotificationsEnabled {
		t.Error("ожидали выключенные уведомления")
	}
}

func TestUserSettingsRepository_Update_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserSettingsRepository(db)

	settings := &model.UserSettings{
		UserID:                -1,
		CheckIntervalMinutes:  10,
		RequestTimeoutSeconds: 10,
		NotificationsEnabled:  true,
	}

	err := repo.Update(context.Background(), settings)

	if err == nil {
		t.Fatal("ожидали ошибку при обновлении отсутствующих настроек")
	}
}
