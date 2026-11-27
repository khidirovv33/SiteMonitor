	package repository

	import (
		"context"
		"database/sql"
		"fmt"

		"sitemonitor/internal/model"
	)

	type NotificationRepository struct {
		db *sql.DB
	}

	func NewNotificationRepository(db *sql.DB) *NotificationRepository {
		return &NotificationRepository{
			db: db,
		}
	}

	func (r *NotificationRepository) Create(
		ctx context.Context,
		notification *model.Notification,
	) error {
		query := `
			INSERT INTO notifications (user_id, site_id, message)
			VALUES ($1, $2, $3)
			RETURNING id, is_read, created_at;
		`

		err := r.db.QueryRowContext(
			ctx,
			query,
			notification.UserID,
			notification.SiteID,
			notification.Message,
		).Scan(
			&notification.ID,
			&notification.IsRead,
			&notification.CreatedAt,
		)

		if err != nil {
			return fmt.Errorf("не удалось создать уведомление: %w", err)
		}

		return nil
	}

	func (r *NotificationRepository) GetAllByUserID(
		ctx context.Context,
		userID int64,
	) ([]model.Notification, error) {
		query := `
			SELECT id, user_id, site_id, message, is_read, created_at
			FROM notifications
			WHERE user_id = $1
			ORDER BY created_at DESC;
		`

		rows, err := r.db.QueryContext(ctx, query, userID)
		if err != nil {
			return nil, fmt.Errorf("не удалось получить уведомления: %w", err)
		}
		defer rows.Close()

		var notifications []model.Notification

		for rows.Next() {
			var notification model.Notification

			err := rows.Scan(
				&notification.ID,
				&notification.UserID,
				&notification.SiteID,
				&notification.Message,
				&notification.IsRead,
				&notification.CreatedAt,
			)
			if err != nil {
				return nil, fmt.Errorf("ошибка чтения уведомления: %w", err)
			}

			notifications = append(notifications, notification)
		}

		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("ошибка перебора уведомлений: %w", err)
		}

		return notifications, nil
	}
