package service

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type StatsRepository interface {
	SitesWithRecentChecks(ctx context.Context, userID int64, limit int) ([]model.SiteWithChecks, error)
	OverviewWindows(
		ctx context.Context,
		userID int64,
		uptimeFrom, uptimeSplit, responseFrom, responseSplit time.Time,
	) (model.OverviewWindows, error)
	ResponseBuckets(ctx context.Context, userID int64, from time.Time, bucket time.Duration) (map[int64]float64, error)
	Incidents(ctx context.Context, filter model.IncidentFilter) ([]model.Incident, error)
}

const (
	DefaultRecentChecks = 36
	MaxRecentChecks     = 100

	DefaultIncidentPeriod = 60 * 24 * time.Hour
	DefaultIncidentLimit  = 200
	MaxIncidentLimit      = 500
)

// ChartRange — период графика на Dashboard и шаг его точек.
type ChartRange struct {
	Span   time.Duration
	Bucket time.Duration
}

var ChartRanges = map[string]ChartRange{
	"24h": {Span: 24 * time.Hour, Bucket: time.Hour},
	"7d":  {Span: 7 * 24 * time.Hour, Bucket: 6 * time.Hour},
	"30d": {Span: 30 * 24 * time.Hour, Bucket: 24 * time.Hour},
}

// StatsService собирает сводки для Dashboard, списка сайтов и инцидентов.
type StatsService struct {
	repository StatsRepository
	now        func() time.Time
}

func NewStatsService(repo StatsRepository) *StatsService {
	return &StatsService{repository: repo, now: time.Now}
}

// SitesWithRecentChecks — сайты и их последние проверки (1..MaxRecentChecks).
func (s *StatsService) SitesWithRecentChecks(
	ctx context.Context,
	userID int64,
	limit int,
) ([]model.SiteWithChecks, error) {
	if limit < 1 {
		limit = DefaultRecentChecks
	}
	if limit > MaxRecentChecks {
		limit = MaxRecentChecks
	}
	return s.repository.SitesWithRecentChecks(ctx, userID, limit)
}

// Overview — аптайм за 30 дней, средний ответ за сутки (оба со сравнением
// с предыдущим периодом) и точки графика за выбранный период.
func (s *StatsService) Overview(ctx context.Context, userID int64, rangeName string) (*model.Overview, error) {
	chartRange, ok := ChartRanges[rangeName]
	if !ok {
		return nil, fmt.Errorf("%w: range=%q", apperrors.ErrInvalidInput, rangeName)
	}

	const day = 24 * time.Hour
	now := s.now()

	windows, err := s.repository.OverviewWindows(
		ctx, userID,
		now.Add(-60*day), now.Add(-30*day),
		now.Add(-2*day), now.Add(-day),
	)
	if err != nil {
		return nil, err
	}

	// Интервалы выровнены по Unix-времени, как и в SQL.
	bucketSeconds := int64(chartRange.Bucket / time.Second)
	start := now.Add(-chartRange.Span).Unix() / bucketSeconds * bucketSeconds

	buckets, err := s.repository.ResponseBuckets(ctx, userID, time.Unix(start, 0), chartRange.Bucket)
	if err != nil {
		return nil, err
	}

	chart := make([]model.ChartBucket, 0, chartRange.Span/chartRange.Bucket+1)
	for t := start; t <= now.Unix(); t += bucketSeconds {
		point := model.ChartBucket{Start: time.Unix(t, 0).UTC()}
		if avg, ok := buckets[t]; ok {
			point.AvgResponseMS = roundMS(sql.NullFloat64{Float64: avg, Valid: true})
		}
		chart = append(chart, point)
	}

	return &model.Overview{
		UptimeNow:     percent(windows.SuccessNow, windows.ChecksNow),
		UptimePrev:    percent(windows.SuccessPrev, windows.ChecksPrev),
		ResponseNow:   roundMS(windows.AvgResponseNow),
		ResponsePrev:  roundMS(windows.AvgResponsePrev),
		BucketSeconds: bucketSeconds,
		Chart:         chart,
	}, nil
}

// Incidents — инциденты, которые шли после filter.From
// (по умолчанию за последние 60 дней), новые первыми.
func (s *StatsService) Incidents(ctx context.Context, filter model.IncidentFilter) ([]model.Incident, error) {
	if filter.From.IsZero() {
		filter.From = s.now().Add(-DefaultIncidentPeriod)
	}
	if filter.Limit < 1 {
		filter.Limit = DefaultIncidentLimit
	}
	if filter.Limit > MaxIncidentLimit {
		filter.Limit = MaxIncidentLimit
	}
	return s.repository.Incidents(ctx, filter)
}

func percent(part, total int) *float64 {
	if total == 0 {
		return nil
	}
	value := float64(part) / float64(total) * 100
	return &value
}

func roundMS(value sql.NullFloat64) *int64 {
	if !value.Valid {
		return nil
	}
	rounded := int64(math.Round(value.Float64))
	return &rounded
}
