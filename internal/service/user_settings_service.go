package service

import (
	"context"
	"fmt"

	"sitemonitor/internal/dto"
	"sitemonitor/internal/model"
)

type UserSettingsService struct {
	repository UserSettingsRepository
}

func NewUserSettingsService(repo UserSettingsRepository) *UserSettingsService {
	return &UserSettingsService{
		repository: repo,
	}
}

func (s *UserSettingsService) GetByUserID(
	ctx context.Context,
	userID int64,
) (*model.UserSettings, error) {
	return s.repository.GetByUserID(ctx, userID)
}

func (s *UserSettingsService) Update(
	ctx context.Context,
	userID int64,
	input *dto.UpdateSettingsRequest,
) (*model.UserSettings, error) {

	// Получаем текущие настройки.
	settings, err := s.repository.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить настройки: %w", err)
	}

	// Обновляем только те поля, которые пришли в запросе.
	if input.CheckIntervalMinutes != nil {
		settings.CheckIntervalMinutes = *input.CheckIntervalMinutes
	}

	if input.RequestTimeoutSeconds != nil {
		settings.RequestTimeoutSeconds = *input.RequestTimeoutSeconds
	}

	if input.NotificationsEnabled != nil {
		settings.NotificationsEnabled = *input.NotificationsEnabled
	}

	// Проверяем допустимые значения.
	if settings.CheckIntervalMinutes < 1 || settings.CheckIntervalMinutes > 60 {
		return nil, fmt.Errorf("интервал проверки должен быть от 1 до 60 минут")
	}

	if settings.RequestTimeoutSeconds < 1 || settings.RequestTimeoutSeconds > 60 {
		return nil, fmt.Errorf("тайм-аут должен быть от 1 до 60 секунд")
	}

	// Сохраняем настройки.
	if err := s.repository.Update(ctx, settings); err != nil {
		return nil, fmt.Errorf("не удалось обновить настройки: %w", err)
	}

	return settings, nil
}
