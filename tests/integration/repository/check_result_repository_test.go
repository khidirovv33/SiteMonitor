package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

// CREATE

func TestCheckResultRepository_Create(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	checkResultRepo := repository.NewCheckResultRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		siteRepo,
		userID,
		"Google",
		"https://google.com",
	)

	result := &model.CheckResult{
		SiteID:         int64(site.ID),
		StatusCode:     sql.NullInt64{Int64: 200, Valid: true},
		ResponseTimeMS: 150,
		ErrorMessage:   sql.NullString{Valid: false},
	}

	err := checkResultRepo.Create(context.Background(), result)

	if err != nil {
		t.Fatalf("не удалось создать результат проверки: %v", err)
	}

	if result.ID == 0 {
		t.Error("ID результата не должен быть равен нулю")
	}

	if result.CheckedAt.IsZero() {
		t.Error("дата проверки не должна быть пустой")
	}
}

// GET BY SITE ID

func TestCheckResultRepository_GetBySiteID(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewCheckResultRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		siteRepo,
		userID,
		"Google",
		"https://google.com",
	)

	firstResult := &model.CheckResult{
		SiteID:         int64(site.ID),
		StatusCode:     sql.NullInt64{Int64: 200, Valid: true},
		ResponseTimeMS: 100,
		ErrorMessage:   sql.NullString{Valid: false},
	}

	secondResult := &model.CheckResult{
		SiteID:         int64(site.ID),
		StatusCode:     sql.NullInt64{Int64: 500, Valid: true},
		ResponseTimeMS: 300,
		ErrorMessage:   sql.NullString{String: "server error", Valid: true},
	}

	if err := repo.Create(context.Background(), firstResult); err != nil {
		t.Fatalf("не удалось создать первую проверку: %v", err)
	}

	time.Sleep(10 * time.Millisecond)

	if err := repo.Create(context.Background(), secondResult); err != nil {
		t.Fatalf("не удалось создать вторую проверку: %v", err)
	}

	results, err := repo.GetBySiteID(
		context.Background(),
		int(site.ID),
	)

	if err != nil {
		t.Fatalf("не удалось получить историю проверок: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("ожидали 2 результата, получили %d", len(results))
	}

	if results[0].ID != secondResult.ID {
		t.Error("история должна сортироваться от новых проверок к старым")
	}

	if results[1].ID != firstResult.ID {
		t.Error("первый результат должен находиться после второго")
	}

	if !results[0].ErrorMessage.Valid {
		t.Error("сообщение об ошибке должно быть сохранено")
	}

	if results[0].ErrorMessage.String != "server error" {
		t.Errorf(
			"ожидали сообщение server error, получили %s",
			results[0].ErrorMessage.String,
		)
	}
}

func TestCheckResultRepository_GetBySiteID_Empty(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewCheckResultRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		siteRepo,
		userID,
		"Google",
		"https://google.com",
	)

	results, err := repo.GetBySiteID(
		context.Background(),
		int(site.ID),
	)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("ожидали пустую историю, получили %d записей", len(results))
	}
}

// GET BY ID

func TestCheckResultRepository_GetByID(t *testing.T) {
	db := openTestDB(t)

	siteRepo := repository.NewSiteRepository(db)
	repo := repository.NewCheckResultRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		siteRepo,
		userID,
		"Google",
		"https://google.com",
	)

	createdResult := &model.CheckResult{
		SiteID:         int64(site.ID),
		StatusCode:     sql.NullInt64{Int64: 200, Valid: true},
		ResponseTimeMS: 250,
		ErrorMessage:   sql.NullString{Valid: false},
	}

	err := repo.Create(context.Background(), createdResult)

	if err != nil {
		t.Fatalf("не удалось создать результат проверки: %v", err)
	}

	result, err := repo.GetByID(
		context.Background(),
		int(createdResult.ID),
	)

	if err != nil {
		t.Fatalf("не удалось получить результат проверки: %v", err)
	}

	if result.ID != createdResult.ID {
		t.Errorf("ожидали ID %d, получили %d", createdResult.ID, result.ID)
	}

	if result.SiteID != int64(site.ID) {
		t.Errorf("неверный SiteID: %d", result.SiteID)
	}

	if !result.StatusCode.Valid || result.StatusCode.Int64 != 200 {
		t.Error("неверный HTTP-статус")
	}

	if result.ResponseTimeMS != 250 {
		t.Errorf("ожидали 250 мс, получили %d", result.ResponseTimeMS)
	}

	if result.ErrorMessage.Valid {
		t.Error("сообщение об ошибке должно быть NULL")
	}
}

func TestCheckResultRepository_GetByID_NotFound(t *testing.T) {
	db := openTestDB(t)

	repo := repository.NewCheckResultRepository(db)

	_, err := repo.GetByID(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrCheckResultNotFound) {
		t.Errorf(
			"ожидали ErrCheckResultNotFound, получили: %v",
			err,
		)
	}
}
