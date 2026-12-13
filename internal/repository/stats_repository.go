package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"sitemonitor/internal/model"
)

// StatsRepository считает сводки мониторинга в БД, чтобы не отдавать
// клиенту всю историю проверок.
type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

// SitesWithRecentChecks возвращает сайты пользователя и до limit последних
// проверок каждого (новые первыми).
func (r *StatsRepository) SitesWithRecentChecks(
	ctx context.Context,
	userID int64,
	limit int,
) ([]model.SiteWithChecks, error) {
	query := `
		SELECT s.id, s.user_id, s.name, s.url, s.is_available, s.created_at,
		       cr.id, cr.status_code, cr.response_time_ms, cr.error_message, cr.checked_at
		FROM sites s
		LEFT JOIN LATERAL (
			SELECT id, status_code, response_time_ms, error_message, checked_at
			FROM check_results
			WHERE site_id = s.id
			ORDER BY checked_at DESC, id DESC
			LIMIT $2
		) cr ON TRUE
		WHERE s.user_id = $1
		ORDER BY s.id, cr.checked_at DESC, cr.id DESC`

	rows, err := r.db.QueryContext(ctx, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить статусы сайтов: %w", err)
	}
	defer rows.Close()

	result := make([]model.SiteWithChecks, 0)
	for rows.Next() {
		var (
			site      model.Site
			checkID   sql.NullInt64
			code      sql.NullInt64
			response  sql.NullInt64
			message   sql.NullString
			checkedAt sql.NullTime
		)
		if err := rows.Scan(
			&site.ID, &site.UserID, &site.Name, &site.URL, &site.IsAvailable, &site.CreatedAt,
			&checkID, &code, &response, &message, &checkedAt,
		); err != nil {
			return nil, fmt.Errorf("ошибка чтения статуса сайта: %w", err)
		}

		if len(result) == 0 || result[len(result)-1].Site.ID != site.ID {
			result = append(result, model.SiteWithChecks{Site: site, Recent: []model.CheckResult{}})
		}

		if checkID.Valid {
			current := &result[len(result)-1]
			current.Recent = append(current.Recent, model.CheckResult{
				ID:             checkID.Int64,
				SiteID:         int64(site.ID),
				SiteName:       site.Name,
				SiteURL:        site.URL,
				StatusCode:     code,
				ResponseTimeMS: response.Int64,
				ErrorMessage:   message,
				CheckedAt:      checkedAt.Time,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора статусов сайтов: %w", err)
	}
	return result, nil
}

// OverviewWindows считает проверки и средний ответ за два соседних окна:
// аптайм — [uptimeFrom, uptimeSplit) и [uptimeSplit, сейчас],
// ответ — [responseFrom, responseSplit) и [responseSplit, сейчас].
// responseFrom не должен быть раньше uptimeFrom.
func (r *StatsRepository) OverviewWindows(
	ctx context.Context,
	userID int64,
	uptimeFrom, uptimeSplit, responseFrom, responseSplit time.Time,
) (model.OverviewWindows, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE cr.checked_at >= $3),
			COUNT(*) FILTER (WHERE cr.checked_at >= $3 AND ` + successSQL + `),
			COUNT(*) FILTER (WHERE cr.checked_at < $3),
			COUNT(*) FILTER (WHERE cr.checked_at < $3 AND ` + successSQL + `),
			(AVG(cr.response_time_ms) FILTER (WHERE cr.checked_at >= $5 AND ` + successSQL + `))::FLOAT8,
			(AVG(cr.response_time_ms) FILTER (WHERE cr.checked_at >= $4 AND cr.checked_at < $5 AND ` + successSQL + `))::FLOAT8
		FROM check_results cr
		JOIN sites s ON s.id = cr.site_id
		WHERE s.user_id = $1 AND cr.checked_at >= $2`

	var w model.OverviewWindows
	err := r.db.QueryRowContext(ctx, query, userID, uptimeFrom, uptimeSplit, responseFrom, responseSplit).Scan(
		&w.ChecksNow, &w.SuccessNow, &w.ChecksPrev, &w.SuccessPrev, &w.AvgResponseNow, &w.AvgResponsePrev,
	)
	if err != nil {
		return w, fmt.Errorf("не удалось посчитать сводку: %w", err)
	}
	return w, nil
}

// ResponseBuckets возвращает средний ответ успешных проверок по интервалам
// длиной bucket, начиная с from. Ключ — начало интервала (Unix-секунды).
func (r *StatsRepository) ResponseBuckets(
	ctx context.Context,
	userID int64,
	from time.Time,
	bucket time.Duration,
) (map[int64]float64, error) {
	seconds := int64(bucket / time.Second)

	query := `
		SELECT (FLOOR(EXTRACT(EPOCH FROM cr.checked_at) / $3::BIGINT) * $3::BIGINT)::BIGINT,
		       AVG(cr.response_time_ms)::FLOAT8
		FROM check_results cr
		JOIN sites s ON s.id = cr.site_id
		WHERE s.user_id = $1 AND cr.checked_at >= $2 AND ` + successSQL + `
		GROUP BY 1`

	rows, err := r.db.QueryContext(ctx, query, userID, from, seconds)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить данные графика: %w", err)
	}
	defer rows.Close()

	buckets := make(map[int64]float64)
	for rows.Next() {
		var start int64
		var avg float64
		if err := rows.Scan(&start, &avg); err != nil {
			return nil, fmt.Errorf("ошибка чтения графика: %w", err)
		}
		buckets[start] = avg
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора графика: %w", err)
	}
	return buckets, nil
}

// Incidents находит серии подряд идущих неудачных проверок («острова»).
//
// Чтобы не сканировать всю историю, для каждого сайта берём проверки,
// начиная с последней успешной до filter.From: так серии внутри окна
// всегда полные, а затянувшийся инцидент виден целиком.
// Возвращаются инциденты, которые продолжались после filter.From.
func (r *StatsRepository) Incidents(
	ctx context.Context,
	filter model.IncidentFilter,
) ([]model.Incident, error) {
	query := `
		WITH user_sites AS (
			SELECT id, name, url FROM sites WHERE user_id = $1
		),
		bounds AS (
			SELECT us.id AS site_id,
			       COALESCE((
			           SELECT MAX(cr.checked_at) FROM check_results cr
			           WHERE cr.site_id = us.id AND cr.checked_at <= $2 AND ` + successSQL + `
			       ), '-infinity'::TIMESTAMPTZ) AS since
			FROM user_sites us
		),
		checks AS (
			SELECT cr.id, cr.site_id, cr.checked_at, ` + successSQL + ` AS ok
			FROM check_results cr
			JOIN bounds b ON b.site_id = cr.site_id
			WHERE cr.checked_at >= b.since
		),
		marked AS (
			SELECT id, site_id, checked_at, ok,
			       COUNT(*) FILTER (WHERE ok)
			           OVER (PARTITION BY site_id ORDER BY checked_at, id) AS grp,
			       MIN(checked_at) FILTER (WHERE ok)
			           OVER (PARTITION BY site_id ORDER BY checked_at, id
			                 ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS next_ok_at
			FROM checks
		),
		streaks AS (
			SELECT site_id,
			       MIN(checked_at) AS started_at,
			       MIN(next_ok_at) AS ended_at,
			       COUNT(*) AS failed_checks,
			       (ARRAY_AGG(id ORDER BY checked_at, id))[1] AS first_id,
			       (ARRAY_AGG(id ORDER BY checked_at DESC, id DESC))[1] AS last_id
			FROM marked
			WHERE NOT ok
			GROUP BY site_id, grp
		)
		SELECT st.first_id, st.site_id, us.name, us.url, st.started_at, st.ended_at, st.failed_checks,
		       cr.id, cr.status_code, cr.response_time_ms, cr.error_message, cr.checked_at
		FROM streaks st
		JOIN user_sites us ON us.id = st.site_id
		JOIN check_results cr ON cr.id = st.last_id
		WHERE (st.ended_at IS NULL OR st.ended_at > $2)
		  AND (NOT $3 OR st.ended_at IS NULL)
		ORDER BY st.started_at DESC, st.first_id DESC
		LIMIT $4`

	rows, err := r.db.QueryContext(ctx, query, filter.UserID, filter.From, filter.ActiveOnly, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить инциденты: %w", err)
	}
	defer rows.Close()

	incidents := make([]model.Incident, 0)
	for rows.Next() {
		var (
			incident model.Incident
			endedAt  sql.NullTime
		)
		if err := rows.Scan(
			&incident.ID, &incident.SiteID, &incident.SiteName, &incident.SiteURL,
			&incident.StartedAt, &endedAt, &incident.FailedChecks,
			&incident.LastError.ID, &incident.LastError.StatusCode, &incident.LastError.ResponseTimeMS,
			&incident.LastError.ErrorMessage, &incident.LastError.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("ошибка чтения инцидента: %w", err)
		}
		if endedAt.Valid {
			ended := endedAt.Time
			incident.EndedAt = &ended
		}
		incident.LastError.SiteID = incident.SiteID
		incident.LastError.SiteName = incident.SiteName
		incident.LastError.SiteURL = incident.SiteURL
		incidents = append(incidents, incident)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка перебора инцидентов: %w", err)
	}
	return incidents, nil
}
