package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type CheckResultRepository struct {
	db *sql.DB
}

func NewCheckResultRepository(db *sql.DB) *CheckResultRepository {
	return &CheckResultRepository{
		db: db,
	}
}

func (r *CheckResultRepository) Create(ctx context.Context, result *model.CheckResult) error {
	query := `
			INSERT INTO check_results (site_id, status_code, response_time_ms, error_message)
			VALUES ($1, $2, $3, $4)
			RETURNING id, checked_at;
		`

	err := r.db.QueryRowContext(
		ctx,
		query,
		result.SiteID,
		result.StatusCode,
		result.ResponseTimeMS,
		result.ErrorMessage,
	).Scan(&result.ID, &result.CheckedAt)

	if err != nil {
		return fmt.Errorf("не удалось сохранить результат проверки: %w", err)
	}
	return nil
}

func (r *CheckResultRepository) GetBySiteID(ctx context.Context, siteID int) ([]model.CheckResult, error) {
	query := `
			SELECT id, site_id, status_code, response_time_ms, error_message, checked_at
			FROM check_results
			WHERE site_id = $1
			ORDER BY checked_at DESC;
		`

	rows, err := r.db.QueryContext(ctx, query, siteID)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить историю проверок: %w", err)
	}
	defer rows.Close()

	var results []model.CheckResult

	for rows.Next() {
		var result model.CheckResult

		err := rows.Scan(
			&result.ID,
			&result.SiteID,
			&result.StatusCode,
			&result.ResponseTimeMS,
			&result.ErrorMessage,
			&result.CheckedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("ошибка чтения результата: %w", err)
		}
		results = append(results, result)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора результатов: %w", err)
	}
	return results, nil
}

func (r *CheckResultRepository) GetByID(ctx context.Context, id int) (*model.CheckResult, error) {

	query := `
		SELECT id, site_id, status_code, response_time_ms,
		error_message, checked_at
		FROM check_results
		WHERE id = $1;
		`

	checkResult := &model.CheckResult{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(

		&checkResult.ID,
		&checkResult.SiteID,
		&checkResult.StatusCode,
		&checkResult.ResponseTimeMS,
		&checkResult.ErrorMessage,
		&checkResult.CheckedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id=%d", apperrors.ErrCheckResultNotFound, id)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось получить результат проверки: %w", err)
	}
	return checkResult, nil

}

func (r *CheckResultRepository) GetAllByUserID(
	ctx context.Context,
	userID int64,
) ([]model.CheckResult, error) {
	query := `
    SELECT
        cr.id,
        cr.site_id,
        s.name,
        s.url,
        cr.status_code,
        cr.response_time_ms,
        cr.error_message,
        cr.checked_at
    FROM check_results cr
    JOIN sites s ON s.id = cr.site_id
    WHERE s.user_id = $1
    ORDER BY cr.checked_at DESC;
`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить историю проверок: %w", err)
	}
	defer rows.Close()

	var results []model.CheckResult

	for rows.Next() {
		var result model.CheckResult

		if err := rows.Scan(
			&result.ID,
			&result.SiteID,
			&result.SiteName,
			&result.SiteURL,
			&result.StatusCode,
			&result.ResponseTimeMS,
			&result.ErrorMessage,
			&result.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("ошибка чтения результата: %w", err)
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора результатов: %w", err)
	}

	return results, nil
}

// successSQL — условие успешной проверки, совпадает с model.CheckResult.Successful.
const successSQL = `(cr.status_code BETWEEN 200 AND 399 AND COALESCE(cr.error_message, '') = '')`

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// filterWhere собирает WHERE для истории пользователя.
// withOutcome=false нужен для счётчиков: они не зависят от фильтра итога.
func filterWhere(filter model.CheckResultFilter, withOutcome bool) (string, []any) {
	conditions := []string{"s.user_id = $1"}
	args := []any{filter.UserID}

	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if filter.SiteID > 0 {
		add("cr.site_id = $%d", filter.SiteID)
	}
	if !filter.From.IsZero() {
		add("cr.checked_at >= $%d", filter.From)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		add("(s.name ILIKE $%[1]d OR s.url ILIKE $%[1]d)", "%"+likeEscaper.Replace(search)+"%")
	}
	if withOutcome {
		switch filter.Outcome {
		case model.CheckOutcomeSuccess:
			conditions = append(conditions, successSQL)
		case model.CheckOutcomeFailed:
			conditions = append(conditions, "NOT "+successSQL)
		}
	}

	return "WHERE " + strings.Join(conditions, " AND "), args
}

// Search возвращает проверки пользователя по фильтру, новые первыми.
// Limit = 0 — без ограничения.
func (r *CheckResultRepository) Search(
	ctx context.Context,
	filter model.CheckResultFilter,
) ([]model.CheckResult, error) {
	where, args := filterWhere(filter, true)

	query := `
		SELECT cr.id, cr.site_id, s.name, s.url, cr.status_code,
		       cr.response_time_ms, cr.error_message, cr.checked_at
		FROM check_results cr
		JOIN sites s ON s.id = cr.site_id
		` + where + `
		ORDER BY cr.checked_at DESC, cr.id DESC`

	if filter.Limit > 0 {
		args = append(args, filter.Limit, filter.Offset)
		query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить историю проверок: %w", err)
	}
	defer rows.Close()

	results := make([]model.CheckResult, 0)
	for rows.Next() {
		var result model.CheckResult
		if err := rows.Scan(
			&result.ID,
			&result.SiteID,
			&result.SiteName,
			&result.SiteURL,
			&result.StatusCode,
			&result.ResponseTimeMS,
			&result.ErrorMessage,
			&result.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("ошибка чтения результата: %w", err)
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора результатов: %w", err)
	}

	return results, nil
}

// Count считает проверки пользователя по фильтру (без учёта Outcome),
// отдельно успешные и неудачные.
func (r *CheckResultRepository) Count(
	ctx context.Context,
	filter model.CheckResultFilter,
) (model.CheckResultCounts, error) {
	where, args := filterWhere(filter, false)

	query := `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE ` + successSQL + `)
		FROM check_results cr
		JOIN sites s ON s.id = cr.site_id
		` + where

	var counts model.CheckResultCounts
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&counts.All, &counts.Success); err != nil {
		return counts, fmt.Errorf("не удалось посчитать проверки: %w", err)
	}
	counts.Failed = counts.All - counts.Success

	return counts, nil
}
