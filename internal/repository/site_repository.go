package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type SiteRepository struct {
	db *sql.DB
}

func NewSiteRepository(db *sql.DB) *SiteRepository {
	return &SiteRepository{
		db: db,
	}
}

func (r *SiteRepository) Create(ctx context.Context, site *model.Site) error {
	query := `
		INSERT INTO sites (user_id, name, url)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		site.UserID,
		site.Name,
		site.URL,
	).Scan(&site.ID, &site.CreatedAt)

	if err != nil {
		return fmt.Errorf("не удалось создать сайт: %w", err)
	}
	return nil
}

func (r *SiteRepository) GetByID(ctx context.Context, id int) (*model.Site, error) {
	query := `
		SELECT id, user_id, name, url, is_available, created_at
        FROM sites
        WHERE id = $1
	`

	site := &model.Site{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&site.ID,
		&site.UserID,
		&site.Name,
		&site.URL,
		&site.IsAvailable,
		&site.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id=%d", apperrors.ErrSiteNotFound, id)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось получить сайт: %w", err)
	}

	return site, nil
}

func (r *SiteRepository) GetAll(ctx context.Context, userID int) ([]model.Site, error) {
	query := `
		SELECT id, user_id, name, url, is_available, created_at
        FROM sites
        WHERE user_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить сайты: %w", err)
	}
	defer rows.Close()

	var sites []model.Site

	for rows.Next() {
		var site model.Site

		err := rows.Scan(
			&site.ID,
			&site.UserID,
			&site.Name,
			&site.URL,
			&site.IsAvailable,
			&site.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения сайта: %w", err)

		}
		sites = append(sites, site)	
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора сайтов: %w", err)
	}
	return sites, nil

}

func (r *SiteRepository) Delete(ctx context.Context, id int) error {
	query := `
		DELETE FROM sites
		WHERE id = $1
	`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить сайт: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось получить количество удалённых строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrSiteNotFound, id)
	}
	return nil
}

func (r *SiteRepository) Update(ctx context.Context, site *model.Site) error {

	query := `
		UPDATE sites
SET name = $1, url = $2
WHERE id = $3;
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		site.Name,
		site.URL,
		site.ID,
	)

	if err != nil {
		return fmt.Errorf("не удалось обновить сайт: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось получить количество обновлённых строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrSiteNotFound, site.ID)
	}

	return nil

}

func (r *SiteRepository) GetAllByUserID(ctx context.Context, userID int) ([]model.Site, error) {

	query := `
		SELECT id, user_id, name, url, is_available, created_at
        FROM sites
        WHERE user_id = $1;
	`

	var sites []model.Site

	rows, err := r.db.QueryContext(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить сайты пользователя: %w", err)
	}
	defer rows.Close()

	for rows.Next() {

		var site model.Site

		err := rows.Scan(
			&site.ID,
			&site.UserID,
			&site.Name,
			&site.URL,
			&site.IsAvailable,
			&site.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("не удалось получить сайт: %w", err)
		}

		sites = append(sites, site)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении сайтов: %w", err)
	}

	return sites, nil
}

func (r *SiteRepository) GetAllSites(ctx context.Context) ([]model.Site, error) {
	query := `
        SELECT id, user_id, name, url, is_available, created_at
        FROM sites
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить все сайты: %w", err)
	}
	defer rows.Close()

	var sites []model.Site

	for rows.Next() {
		var site model.Site

		err := rows.Scan(
			&site.ID,
			&site.UserID,
			&site.Name,
			&site.URL,
			&site.IsAvailable,
			&site.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения сайта: %w", err)
		}

		sites = append(sites, site)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора сайтов: %w", err)
	}
	return sites, nil
}

func (r *SiteRepository) UpdateAvailability(
	ctx context.Context,
	siteID int,
	isAvailable bool,
) error {
	query := `
		UPDATE sites
		SET is_available = $1
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, isAvailable, siteID)
	if err != nil {
		return fmt.Errorf("не удалось обновить доступность сайта: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось получить количество обновлённых строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrSiteNotFound, siteID)
	}

	return nil
}
