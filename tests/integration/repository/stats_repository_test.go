package repository_test

import (
	"context"
	"database/sql"
	"sort"
	"testing"
	"time"

	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

func TestStatsRepository_Incidents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewStatsRepository(db)

	userID := createSiteTestUser(t, db)
	otherUserID := createSiteTestUser(t, db)

	siteA := createSiteTestRecord(t, siteRepo, userID, "A", "https://a.example")
	siteB := createSiteTestRecord(t, siteRepo, userID, "B", "https://b.example")
	siteD := createSiteTestRecord(t, siteRepo, userID, "D", "https://d.example")
	foreign := createSiteTestRecord(t, siteRepo, otherUserID, "Foreign", "https://f.example")

	ok := sql.NullInt64{Int64: 200, Valid: true}
	fail := sql.NullInt64{Int64: 503, Valid: true}
	none := sql.NullString{}
	timeout := sql.NullString{String: "timeout", Valid: true}

	now := time.Now().UTC().Truncate(time.Second)
	h := time.Hour
	d := 24 * time.Hour

	// A: решённый инцидент (-9h..-7h) и текущий с -5h.
	insertCheck(t, db, siteA.ID, ok, 100, none, now.Add(-10*h))
	insertCheck(t, db, siteA.ID, fail, 100, none, now.Add(-9*h))
	insertCheck(t, db, siteA.ID, fail, 100, none, now.Add(-8*h))
	insertCheck(t, db, siteA.ID, ok, 100, none, now.Add(-7*h))
	insertCheck(t, db, siteA.ID, fail, 100, none, now.Add(-5*h))
	insertCheck(t, db, siteA.ID, sql.NullInt64{}, 5000, timeout, now.Add(-4*h))

	// B: старый инцидент до окна (не попадает) и инцидент на границе окна.
	insertCheck(t, db, siteB.ID, fail, 100, none, now.Add(-45*d))
	insertCheck(t, db, siteB.ID, ok, 100, none, now.Add(-44*d))
	insertCheck(t, db, siteB.ID, ok, 100, none, now.Add(-35*d))
	insertCheck(t, db, siteB.ID, fail, 100, none, now.Add(-32*d))
	insertCheck(t, db, siteB.ID, fail, 100, none, now.Add(-31*d))
	insertCheck(t, db, siteB.ID, ok, 100, none, now.Add(-29*d))
	insertCheck(t, db, siteB.ID, ok, 100, none, now.Add(-20*d))

	// D: ни одной успешной проверки — инцидент идёт с первой.
	insertCheck(t, db, siteD.ID, fail, 100, none, now.Add(-40*d))
	insertCheck(t, db, siteD.ID, fail, 100, none, now.Add(-1*d))

	insertCheck(t, db, foreign.ID, fail, 100, none, now.Add(-1*h))

	incidents, err := repo.Incidents(ctx, model.IncidentFilter{
		UserID: int64(userID),
		From:   now.Add(-30 * d),
		Limit:  100,
	})
	if err != nil {
		t.Fatal(err)
	}

	type expected struct {
		site    int
		start   time.Time
		end     *time.Time
		failed  int
		lastErr string
	}
	endA := now.Add(-7 * h)
	endB := now.Add(-29 * d)
	want := []expected{
		{siteA.ID, now.Add(-5 * h), nil, 2, "timeout"},
		{siteA.ID, now.Add(-9 * h), &endA, 2, ""},
		{siteB.ID, now.Add(-32 * d), &endB, 2, ""},
		{siteD.ID, now.Add(-40 * d), nil, 2, ""},
	}

	if len(incidents) != len(want) {
		t.Fatalf("ожидали %d инцидента, получили %d: %+v", len(want), len(incidents), incidents)
	}
	for i, w := range want {
		got := incidents[i]
		if got.SiteID != int64(w.site) || !got.StartedAt.Equal(w.start) || got.FailedChecks != w.failed {
			t.Errorf("инцидент %d: ожидали сайт %d с %v (%d проверки), получили %+v", i, w.site, w.start, w.failed, got)
		}
		if (w.end == nil) != (got.EndedAt == nil) || (w.end != nil && !got.EndedAt.Equal(*w.end)) {
			t.Errorf("инцидент %d: неверный конец %v", i, got.EndedAt)
		}
		if got.LastError.ErrorMessage.String != w.lastErr || got.LastError.SiteName == "" {
			t.Errorf("инцидент %d: неверная последняя ошибка %+v", i, got.LastError)
		}
	}

	active, err := repo.Incidents(ctx, model.IncidentFilter{
		UserID:     int64(userID),
		From:       now.Add(-30 * d),
		ActiveOnly: true,
		Limit:      100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 2 || active[0].SiteID != int64(siteA.ID) || active[1].SiteID != int64(siteD.ID) {
		t.Errorf("ожидали активные инциденты A и D, получили %+v", active)
	}
}

func TestStatsRepository_OverviewAndSites(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewStatsRepository(db)

	userID := createSiteTestUser(t, db)
	otherUserID := createSiteTestUser(t, db)

	site := createSiteTestRecord(t, siteRepo, userID, "E", "https://e.example")
	empty := createSiteTestRecord(t, siteRepo, userID, "Empty", "https://empty.example")
	foreign := createSiteTestRecord(t, siteRepo, otherUserID, "Foreign", "https://f.example")

	ok := sql.NullInt64{Int64: 200, Valid: true}
	fail := sql.NullInt64{Int64: 500, Valid: true}
	none := sql.NullString{}

	now := time.Now().UTC().Truncate(time.Second)
	h := time.Hour
	d := 24 * time.Hour

	insertCheck(t, db, site.ID, ok, 100, none, now.Add(-1*h))
	insertCheck(t, db, site.ID, ok, 300, none, now.Add(-2*h))
	insertCheck(t, db, site.ID, fail, 900, none, now.Add(-3*h))
	insertCheck(t, db, site.ID, ok, 500, none, now.Add(-30*h))
	insertCheck(t, db, site.ID, ok, 50, none, now.Add(-40*d))
	insertCheck(t, db, site.ID, fail, 50, none, now.Add(-41*d))
	insertCheck(t, db, site.ID, ok, 50, none, now.Add(-70*d))
	insertCheck(t, db, foreign.ID, ok, 1, none, now.Add(-1*h))

	t.Run("overview windows", func(t *testing.T) {
		w, err := repo.OverviewWindows(ctx, int64(userID), now.Add(-60*d), now.Add(-30*d), now.Add(-2*d), now.Add(-d))
		if err != nil {
			t.Fatal(err)
		}
		if w.ChecksNow != 4 || w.SuccessNow != 3 || w.ChecksPrev != 2 || w.SuccessPrev != 1 {
			t.Errorf("неверные счётчики: %+v", w)
		}
		if w.AvgResponseNow.Float64 != 200 || w.AvgResponsePrev.Float64 != 500 {
			t.Errorf("неверный средний ответ: %+v", w)
		}
	})

	t.Run("response buckets", func(t *testing.T) {
		buckets, err := repo.ResponseBuckets(ctx, int64(userID), now.Add(-150*time.Minute), time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		values := []float64{}
		for start, value := range buckets {
			if start%3600 != 0 {
				t.Errorf("начало интервала не выровнено по часу: %d", start)
			}
			values = append(values, value)
		}
		sort.Float64s(values)
		if len(values) != 2 || values[0] != 100 || values[1] != 300 {
			t.Errorf("ожидали интервалы 100 и 300 мс, получили %v", values)
		}
	})

	t.Run("sites with recent checks", func(t *testing.T) {
		sites, err := repo.SitesWithRecentChecks(ctx, int64(userID), 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(sites) != 2 || sites[0].Site.ID != site.ID || sites[1].Site.ID != empty.ID {
			t.Fatalf("ожидали сайты E и Empty, получили %+v", sites)
		}
		recent := sites[0].Recent
		if len(recent) != 2 || recent[0].ResponseTimeMS != 100 || recent[1].ResponseTimeMS != 300 {
			t.Errorf("ожидали две последние проверки, получили %+v", recent)
		}
		if recent[0].SiteName != "E" || len(sites[1].Recent) != 0 {
			t.Errorf("неверные данные сайтов: %+v", sites)
		}
	})
}
