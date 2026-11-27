package repository

import (
	"context"
	"database/sql"
	"fmt"

	"sitemonitor/internal/model"
)

type UserSettingsRepository struct {
	db *sql.DB
}

func NewUserSettingsRepository(db *sql.DB) *UserSettingsRepository {
	return &UserSettingsRepository{
		db: db,
	}
}

func (r *UserSettingsRepository) GetByUserID(
	ctx context.Context,
	userID int64,
) (*model.UserSettings, error) {

	// Если настроек ещё нет, создаём запись со значениями по умолчанию.
	insertQuery := `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING;
	`

	_, err := r.db.ExecContext(ctx, insertQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать настройки пользователя: %w", err)
	}

	// Получаем настройки пользователя.
	selectQuery := `
		SELECT id, user_id, check_interval_minutes,
		       request_timeout_seconds, notifications_enabled
		FROM user_settings
		WHERE user_id = $1;
	`

	settings := &model.UserSettings{}

	err = r.db.QueryRowContext(ctx, selectQuery, userID).Scan(
		&settings.ID,
		&settings.UserID,
		&settings.CheckIntervalMinutes,
		&settings.RequestTimeoutSeconds,
		&settings.NotificationsEnabled,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить настройки пользователя: %w", err)
	}

	return settings, nil
}

func (r *UserSettingsRepository) Update(
	ctx context.Context,
	settings *model.UserSettings,
) error {

	query := `
		UPDATE user_settings
		SET check_interval_minutes = $1,
		    request_timeout_seconds = $2,
		    notifications_enabled = $3
		WHERE user_id = $4;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		settings.CheckIntervalMinutes,
		settings.RequestTimeoutSeconds,
		settings.NotificationsEnabled,
		settings.UserID,
	)
	if err != nil {
		return fmt.Errorf("не удалось обновить настройки пользователя: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось проверить обновлённые строки: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("настройки пользователя не найдены: user_id=%d", settings.UserID)
	}

	return nil
}
