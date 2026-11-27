package monitoring

import (
	"context"
	"log"
	"time"
)

func StartMonitoring(
	ctx context.Context,
	monitoringService *MonitoringService,
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Автоматический мониторинг запущен")

	for {
		select {
		case <-ctx.Done():
			log.Println("Автоматический мониторинг остановлен")
			return

		case <-ticker.C:
			log.Println("Начинается проверка сайтов")

			if err := monitoringService.RunOnce(ctx); err != nil {
				log.Printf("Ошибка мониторинга: %v", err)
			}

			log.Println("Проверка сайтов завершена")
		}
	}
}
