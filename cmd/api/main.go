	package main

	import (
		"context"
		"errors"
		"log"
		"net/http"
		"os"
		"os/signal"
		"syscall"
		"time"

		"sitemonitor/internal/app"
		"sitemonitor/internal/service/monitoring"
	)

	func main() {
		application, err := app.New()
		if err != nil {
			log.Fatal("Ошибка запуска приложения: ", err)
		}

		defer application.DB.Close()

		// Контекст для корректной остановки приложения
		ctx, stop := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)
		defer stop()

		// Запускаем автоматический мониторинг
		monitoringDone := make(chan struct{})

		go func() {
			defer close(monitoringDone)

			monitoring.StartMonitoring(
				ctx,
				application.MonitoringService,
				5*time.Minute,
			)
		}()

		// Создаём HTTP-сервер
		server := &http.Server{
			Addr:    ":8080",
			Handler: application.Handler,
		}

		serverErrors := make(chan error, 1)

		log.Println("SiteMonitor запущен на http://localhost:8080")

		go func() {
			serverErrors <- server.ListenAndServe()
		}()

		// Ждём остановки сервера или сигнала завершения
		select {
		case err := <-serverErrors:
			if !errors.Is(err, http.ErrServerClosed) {
				log.Printf("Ошибка сервера: %v", err)
			}

		case <-ctx.Done():
			log.Println("Получен сигнал остановки")
		}

		stop()

		// Даём HTTP-запросам до 10 секунд на завершение
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Ошибка завершения сервера: %v", err)

			if closeErr := server.Close(); closeErr != nil {
				log.Printf("Ошибка принудительной остановки: %v", closeErr)
			}
		}

		// Ждём завершения мониторинга
		<-monitoringDone

		log.Println("SiteMonitor полностью остановлен")
	}
