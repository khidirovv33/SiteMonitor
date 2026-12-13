package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type statsRepoMock struct {
	recentLimit    int
	windows        model.OverviewWindows
	windowArgs     []time.Time
	buckets        map[int64]float64
	bucketFrom     time.Time
	bucketSize     time.Duration
	incidentFilter model.IncidentFilter
	err            error
}

func (m *statsRepoMock) SitesWithRecentChecks(ctx context.Context, userID int64, limit int) ([]model.SiteWithChecks, error) {
	m.recentLimit = limit
	return nil, m.err
}

func (m *statsRepoMock) OverviewWindows(
	ctx context.Context,
	userID int64,
	uptimeFrom, uptimeSplit, responseFrom, responseSplit time.Time,
) (model.OverviewWindows, error) {
	m.windowArgs = []time.Time{uptimeFrom, uptimeSplit, responseFrom, responseSplit}
	return m.windows, m.err
}

func (m *statsRepoMock) ResponseBuckets(
	ctx context.Context,
	userID int64,
	from time.Time,
	bucket time.Duration,
) (map[int64]float64, error) {
	m.bucketFrom, m.bucketSize = from, bucket
	return m.buckets, nil
}

func (m *statsRepoMock) Incidents(ctx context.Context, filter model.IncidentFilter) ([]model.Incident, error) {
	m.incidentFilter = filter
	return nil, m.err
}

var fixedNow = time.Date(2026, 12, 13, 10, 30, 0, 0, time.UTC)

func newStatsService(repo *statsRepoMock) *StatsService {
	s := NewStatsService(repo)
	s.now = func() time.Time { return fixedNow }
	return s
}

func TestStatsService_Overview(t *testing.T) {
	repo := &statsRepoMock{
		windows: model.OverviewWindows{
			ChecksNow: 200, SuccessNow: 199,
			ChecksPrev: 0, SuccessPrev: 0,
			AvgResponseNow:  sql.NullFloat64{Float64: 385.6, Valid: true},
			AvgResponsePrev: sql.NullFloat64{},
		},
		buckets: map[int64]float64{
			time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC).Unix(): 120.4,
		},
	}

	overview, err := newStatsService(repo).Overview(context.Background(), 1, "24h")
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	day := 24 * time.Hour
	want := []time.Time{fixedNow.Add(-60 * day), fixedNow.Add(-30 * day), fixedNow.Add(-2 * day), fixedNow.Add(-day)}
	for i := range want {
		if !repo.windowArgs[i].Equal(want[i]) {
			t.Errorf("окно %d: ожидали %v, получили %v", i, want[i], repo.windowArgs[i])
		}
	}

	if overview.UptimeNow == nil || *overview.UptimeNow != 99.5 {
		t.Errorf("ожидали аптайм 99.5, получили %v", overview.UptimeNow)
	}
	if overview.UptimePrev != nil {
		t.Errorf("без проверок аптайм должен быть nil, получили %v", *overview.UptimePrev)
	}
	if overview.ResponseNow == nil || *overview.ResponseNow != 386 || overview.ResponsePrev != nil {
		t.Errorf("неверный средний ответ: %v / %v", overview.ResponseNow, overview.ResponsePrev)
	}

	// 24h по часу: с 10:00 вчера до 10:00 сегодня — 25 точек.
	if !repo.bucketFrom.Equal(time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)) || repo.bucketSize != time.Hour {
		t.Errorf("неверный запрос графика: %v / %v", repo.bucketFrom, repo.bucketSize)
	}
	if len(overview.Chart) != 25 || overview.BucketSeconds != 3600 {
		t.Fatalf("ожидали 25 точек по 3600 с, получили %d по %d", len(overview.Chart), overview.BucketSeconds)
	}

	filled := 0
	for _, point := range overview.Chart {
		if point.AvgResponseMS != nil {
			filled++
			if !point.Start.Equal(time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)) || *point.AvgResponseMS != 120 {
				t.Errorf("неверная точка: %v %d", point.Start, *point.AvgResponseMS)
			}
		}
	}
	if filled != 1 {
		t.Errorf("ожидали одну точку с данными, получили %d", filled)
	}
}

func TestStatsService_Overview_Ranges(t *testing.T) {
	cases := map[string]int{"7d": 29, "30d": 31}
	for name, points := range cases {
		overview, err := newStatsService(&statsRepoMock{}).Overview(context.Background(), 1, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(overview.Chart) != points {
			t.Errorf("%s: ожидали %d точек, получили %d", name, points, len(overview.Chart))
		}
	}

	_, err := newStatsService(&statsRepoMock{}).Overview(context.Background(), 1, "1y")
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Errorf("ожидали ErrInvalidInput, получили %v", err)
	}
}

func TestStatsService_Overview_RepositoryError(t *testing.T) {
	expected := errors.New("db down")
	_, err := newStatsService(&statsRepoMock{err: expected}).Overview(context.Background(), 1, "24h")
	if !errors.Is(err, expected) {
		t.Errorf("ожидали ошибку БД, получили %v", err)
	}
}

func TestStatsService_SitesWithRecentChecks_Limit(t *testing.T) {
	cases := map[int]int{0: DefaultRecentChecks, 10: 10, 1000: MaxRecentChecks}
	for in, want := range cases {
		repo := &statsRepoMock{}
		_, _ = newStatsService(repo).SitesWithRecentChecks(context.Background(), 1, in)
		if repo.recentLimit != want {
			t.Errorf("recent=%d: ожидали %d, получили %d", in, want, repo.recentLimit)
		}
	}
}

func TestStatsService_Incidents_Defaults(t *testing.T) {
	repo := &statsRepoMock{}
	_, _ = newStatsService(repo).Incidents(context.Background(), model.IncidentFilter{UserID: 3, Limit: 9999})

	f := repo.incidentFilter
	if !f.From.Equal(fixedNow.Add(-DefaultIncidentPeriod)) || f.Limit != MaxIncidentLimit || f.UserID != 3 {
		t.Errorf("неверные значения по умолчанию: %+v", f)
	}

	from := fixedNow.Add(-time.Hour)
	_, _ = newStatsService(repo).Incidents(context.Background(), model.IncidentFilter{From: from})
	if !repo.incidentFilter.From.Equal(from) || repo.incidentFilter.Limit != DefaultIncidentLimit {
		t.Errorf("заданный from должен сохраниться: %+v", repo.incidentFilter)
	}
}
