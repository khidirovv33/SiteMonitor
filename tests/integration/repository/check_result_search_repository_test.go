package repository_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

func insertCheck(
	t *testing.T,
	db *sql.DB,
	siteID int,
	statusCode sql.NullInt64,
	responseMS int64,
	errorMessage sql.NullString,
	checkedAt time.Time,
) {
	t.Helper()

	_, err := db.ExecContext(
		context.Background(),
		`INSERT INTO check_results (site_id, status_code, response_time_ms, error_message, checked_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		siteID, statusCode, responseMS, errorMessage, checkedAt,
	)
	if err != nil {
		t.Fatalf("не удалось вставить проверку: %v", err)
	}
}

func TestCheckResultRepository_SearchAndCount(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewCheckResultRepository(db)

	userID := createSiteTestUser(t, db)
	otherUserID := createSiteTestUser(t, db)

	shop := createSiteTestRecord(t, siteRepo, userID, "My Shop", "https://shop.example")
	blog := createSiteTestRecord(t, siteRepo, userID, "Blog 100%", "https://blog.example")
	foreign := createSiteTestRecord(t, siteRepo, otherUserID, "Foreign", "https://foreign.example")

	ok := sql.NullInt64{Int64: 200, Valid: true}
	fail := sql.NullInt64{Int64: 503, Valid: true}
	noError := sql.NullString{}
	emptyError := sql.NullString{String: "", Valid: true}
	timeout := sql.NullString{String: "timeout", Valid: true}

	now := time.Now().UTC().Truncate(time.Second)
	day := 24 * time.Hour

	insertCheck(t, db, shop.ID, ok, 100, noError, now.Add(-1*time.Hour))
	insertCheck(t, db, shop.ID, fail, 200, noError, now.Add(-2*time.Hour))
	insertCheck(t, db, shop.ID, sql.NullInt64{}, 5000, timeout, now.Add(-10*day))
	insertCheck(t, db, blog.ID, ok, 300, emptyError, now.Add(-3*time.Hour))
	insertCheck(t, db, blog.ID, ok, 400, noError, now.Add(-20*day))
	insertCheck(t, db, foreign.ID, ok, 100, noError, now)

	t.Run("all checks of the user, newest first", func(t *testing.T) {
		filter := model.CheckResultFilter{UserID: int64(userID)}

		counts, err := repo.Count(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if counts != (model.CheckResultCounts{All: 5, Success: 3, Failed: 2}) {
			t.Errorf("неверные счётчики: %+v", counts)
		}

		items, err := repo.Search(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 5 {
			t.Fatalf("ожидали 5 проверок, получили %d", len(items))
		}
		for i := 1; i < len(items); i++ {
			if items[i].CheckedAt.After(items[i-1].CheckedAt) {
				t.Error("проверки должны идти от новых к старым")
			}
		}
		if items[0].SiteName != "My Shop" || items[0].SiteURL != "https://shop.example" {
			t.Errorf("нет данных сайта: %+v", items[0])
		}
	})

	t.Run("pagination", func(t *testing.T) {
		items, err := repo.Search(ctx, model.CheckResultFilter{UserID: int64(userID), Limit: 2, Offset: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 2 || items[0].ResponseTimeMS != 300 {
			t.Errorf("неверная вторая страница: %+v", items)
		}
	})

	t.Run("outcome", func(t *testing.T) {
		failed, err := repo.Search(ctx, model.CheckResultFilter{UserID: int64(userID), Outcome: model.CheckOutcomeFailed})
		if err != nil {
			t.Fatal(err)
		}
		if len(failed) != 2 {
			t.Errorf("ожидали 2 неудачные проверки, получили %d", len(failed))
		}
		for _, item := range failed {
			if item.Successful() {
				t.Errorf("успешная проверка в failed: %+v", item)
			}
		}
	})

	t.Run("site, period and search", func(t *testing.T) {
		filter := model.CheckResultFilter{
			UserID: int64(userID),
			SiteID: int64(shop.ID),
			From:   now.Add(-7 * day),
		}
		counts, err := repo.Count(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if counts != (model.CheckResultCounts{All: 2, Success: 1, Failed: 1}) {
			t.Errorf("фильтр по сайту и периоду: %+v", counts)
		}

		counts, err = repo.Count(ctx, model.CheckResultFilter{UserID: int64(userID), Search: "BLOG"})
		if err != nil {
			t.Fatal(err)
		}
		if counts.All != 2 {
			t.Errorf("поиск без учёта регистра: ожидали 2, получили %d", counts.All)
		}

		// «%» ищется как символ, а не как шаблон.
		counts, err = repo.Count(ctx, model.CheckResultFilter{UserID: int64(userID), Search: "100%"})
		if err != nil {
			t.Fatal(err)
		}
		if counts.All != 2 {
			t.Errorf("поиск по «100%%»: ожидали 2, получили %d", counts.All)
		}
		counts, _ = repo.Count(ctx, model.CheckResultFilter{UserID: int64(userID), Search: "%"})
		if counts.All != 2 {
			t.Errorf("поиск по «%%» должен найти только Blog 100%%, получили %d", counts.All)
		}
	})

	t.Run("other user's site is not visible", func(t *testing.T) {
		counts, err := repo.Count(ctx, model.CheckResultFilter{UserID: int64(userID), SiteID: int64(foreign.ID)})
		if err != nil {
			t.Fatal(err)
		}
		if counts.All != 0 {
			t.Errorf("чужие проверки попали в выборку: %+v", counts)
		}
	})
}
