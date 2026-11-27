package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"sitemonitor/internal/model"
	"sitemonitor/internal/service"
)

type MonitoringService struct {
	siteService         *service.SiteService
	checkResultService  *service.CheckResultService
	notificationService *service.NotificationService
}

func NewMonitoringService(
	siteService *service.SiteService,
	checkResultService *service.CheckResultService,
	notificationService *service.NotificationService,
) *MonitoringService {
	return &MonitoringService{
		siteService:         siteService,
		checkResultService:  checkResultService,
		notificationService: notificationService,
	}
}

func (s *MonitoringService) RunOnce(ctx context.Context) error {
	sites, err := s.siteService.GetAllSites(ctx)
	if err != nil {
		return fmt.Errorf("не удалось получить сайты: %w", err)
	}

	var runErr error

	for _, site := range sites {
		statusCode, responseTime, checkErr := service.CheckSite(site.URL)
		isAvailable := checkErr == nil && statusCode < 400

		result := &model.CheckResult{
			SiteID:         int64(site.ID),
			ResponseTimeMS: responseTime,
		}

		if checkErr != nil {
			result.ErrorMessage = sql.NullString{
				String: checkErr.Error(),
				Valid:  true,
			}
		} else {
			result.StatusCode = sql.NullInt64{
				Int64: int64(statusCode),
				Valid: true,
			}
		}

		if err := s.checkResultService.Create(ctx, result); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("сайт ID=%d: не удалось сохранить результат: %w", site.ID, err),
			)
		}
		wasAvailable := site.IsAvailable.Bool
		wasChecked := site.IsAvailable.Valid

		becameUnavailable := wasChecked && wasAvailable && !isAvailable
		becameAvailable := wasChecked && !wasAvailable && isAvailable
		firstCheckUnavailable := !wasChecked && !isAvailable

		if becameUnavailable || becameAvailable || firstCheckUnavailable {
			message := ""

			if becameAvailable {
				message = fmt.Sprintf("Сайт %s снова доступен", site.URL)
			} else if checkErr != nil {
				message = fmt.Sprintf(
					"Сайт %s недоступен: %s",
					site.URL,
					checkErr.Error(),
				)
			} else {
				message = fmt.Sprintf(
					"Сайт %s вернул HTTP-статус %d",
					site.URL,
					statusCode,
				)
			}

			notification := &model.Notification{
				UserID:  int64(site.UserID),
				SiteID:  int64(site.ID),
				Message: message,
			}

			if err := s.notificationService.Create(ctx, notification); err != nil {
				runErr = errors.Join(
					runErr,
					fmt.Errorf("сайт ID=%d: не удалось создать уведомление: %w", site.ID, err),
				)
				continue
			}
		}
		if err := s.siteService.UpdateAvailability(ctx, site.ID, isAvailable); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("сайт ID=%d: не удалось обновить состояние: %w", site.ID, err),
			)
		}
	}

	return runErr
}
