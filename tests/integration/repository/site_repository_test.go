package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

// Вспомогательная функция: создаём тестового пользователя.
func createSiteTestUser(t *testing.T, db *sql.DB) int {
	t.Helper()

	email := fmt.Sprintf("site-test-%d@example.com", time.Now().UnixNano())

	var userID int

	err := db.QueryRowContext(
		context.Background(),
		`INSERT INTO users (email, password_hash)
		 VALUES ($1, $2)
		 RETURNING id`,
		email,
		"test-password-hash",
	).Scan(&userID)

	if err != nil {
		t.Fatalf("не удалось создать тестового пользователя: %v", err)
	}

	t.Cleanup(func() {
		_, err := db.ExecContext(
			context.Background(),
			`DELETE FROM users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("не удалось удалить тестового пользователя: %v", err)
		}
	})

	return userID
}

// Вспомогательная функция: создаём тестовый сайт.
func createSiteTestRecord(
	t *testing.T,
	repo *repository.SiteRepository,
	userID int,
	name string,
	url string,
) *model.Site {
	t.Helper()

	site := &model.Site{
		UserID: userID,
		Name:   name,
		URL:    url,
	}

	err := repo.Create(context.Background(), site)
	if err != nil {
		t.Fatalf("не удалось создать тестовый сайт: %v", err)
	}

	return site
}

// CREATE

func TestSiteRepository_Create(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	site := &model.Site{
		UserID: userID,
		Name:   "Google",
		URL:    "https://google.com",
	}

	err := repo.Create(context.Background(), site)

	if err != nil {
		t.Fatalf("не удалось создать сайт: %v", err)
	}

	if site.ID == 0 {
		t.Error("ID сайта не должен быть равен нулю")
	}

	if site.CreatedAt.IsZero() {
		t.Error("дата создания сайта не должна быть пустой")
	}
}

// GET BY ID

func TestSiteRepository_GetByID(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	createdSite := createSiteTestRecord(
		t,
		repo,
		userID,
		"Google",
		"https://google.com",
	)

	site, err := repo.GetByID(context.Background(), createdSite.ID)

	if err != nil {
		t.Fatalf("не удалось получить сайт: %v", err)
	}

	if site.ID != createdSite.ID {
		t.Errorf("ожидали ID %d, получили %d", createdSite.ID, site.ID)
	}

	if site.UserID != userID {
		t.Errorf("ожидали UserID %d, получили %d", userID, site.UserID)
	}

	if site.Name != "Google" {
		t.Errorf("ожидали имя Google, получили %s", site.Name)
	}

	if site.URL != "https://google.com" {
		t.Errorf("неверный URL: %s", site.URL)
	}

	if site.IsAvailable.Valid {
		t.Error("доступность нового сайта должна быть NULL")
	}
}

func TestSiteRepository_GetByID_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	_, err := repo.GetByID(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrSiteNotFound) {
		t.Errorf("ожидали ErrSiteNotFound, получили: %v", err)
	}
}

// GET ALL BY USER ID

func TestSiteRepository_GetAllByUserID(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)
	anotherUserID := createSiteTestUser(t, db)

	createSiteTestRecord(t, repo, userID, "Google", "https://google.com")
	createSiteTestRecord(t, repo, userID, "YouTube", "https://youtube.com")
	createSiteTestRecord(t, repo, anotherUserID, "GitHub", "https://github.com")

	sites, err := repo.GetAllByUserID(context.Background(), userID)

	if err != nil {
		t.Fatalf("не удалось получить сайты пользователя: %v", err)
	}

	if len(sites) != 2 {
		t.Fatalf("ожидали 2 сайта, получили %d", len(sites))
	}

	for _, site := range sites {
		if site.UserID != userID {
			t.Errorf(
				"получен сайт другого пользователя: UserID=%d",
				site.UserID,
			)
		}
	}
}

// GET ALL SITES

func TestSiteRepository_GetAllSites(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	createdSite := createSiteTestRecord(
		t,
		repo,
		userID,
		"Google",
		"https://google.com",
	)

	sites, err := repo.GetAllSites(context.Background())

	if err != nil {
		t.Fatalf("не удалось получить все сайты: %v", err)
	}

	found := false

	for _, site := range sites {
		if site.ID == createdSite.ID {
			found = true
			break
		}
	}

	if !found {
		t.Error("созданный сайт отсутствует в общем списке")
	}
}

// UPDATE

func TestSiteRepository_Update(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		repo,
		userID,
		"Google",
		"https://google.com",
	)

	site.Name = "Updated Google"
	site.URL = "https://google.ru"

	err := repo.Update(context.Background(), site)

	if err != nil {
		t.Fatalf("не удалось обновить сайт: %v", err)
	}

	updatedSite, err := repo.GetByID(context.Background(), site.ID)

	if err != nil {
		t.Fatalf("не удалось получить обновлённый сайт: %v", err)
	}

	if updatedSite.Name != "Updated Google" {
		t.Errorf("имя не обновилось: %s", updatedSite.Name)
	}

	if updatedSite.URL != "https://google.ru" {
		t.Errorf("URL не обновился: %s", updatedSite.URL)
	}
}

func TestSiteRepository_Update_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	site := &model.Site{
		ID:   -1,
		Name: "Updated Google",
		URL:  "https://google.ru",
	}

	err := repo.Update(context.Background(), site)

	if !errors.Is(err, apperrors.ErrSiteNotFound) {
		t.Errorf("ожидали ErrSiteNotFound, получили: %v", err)
	}
}

// DELETE

func TestSiteRepository_Delete(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		repo,
		userID,
		"Google",
		"https://google.com",
	)

	err := repo.Delete(context.Background(), site.ID)

	if err != nil {
		t.Fatalf("не удалось удалить сайт: %v", err)
	}

	_, err = repo.GetByID(context.Background(), site.ID)

	if !errors.Is(err, apperrors.ErrSiteNotFound) {
		t.Errorf("ожидали ErrSiteNotFound после удаления, получили: %v", err)
	}
}

func TestSiteRepository_Delete_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	err := repo.Delete(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrSiteNotFound) {
		t.Errorf("ожидали ErrSiteNotFound, получили: %v", err)
	}
}

// UPDATE AVAILABILITY

func TestSiteRepository_UpdateAvailability(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	userID := createSiteTestUser(t, db)

	site := createSiteTestRecord(
		t,
		repo,
		userID,
		"Google",
		"https://google.com",
	)

	err := repo.UpdateAvailability(
		context.Background(),
		site.ID,
		true,
	)

	if err != nil {
		t.Fatalf("не удалось обновить доступность сайта: %v", err)
	}

	updatedSite, err := repo.GetByID(context.Background(), site.ID)

	if err != nil {
		t.Fatalf("не удалось получить сайт: %v", err)
	}

	if !updatedSite.IsAvailable.Valid {
		t.Fatal("доступность сайта должна иметь значение")
	}

	if !updatedSite.IsAvailable.Bool {
		t.Error("ожидали доступность true")
	}

	err = repo.UpdateAvailability(
		context.Background(),
		site.ID,
		false,
	)

	if err != nil {
		t.Fatalf("не удалось изменить доступность сайта: %v", err)
	}

	updatedSite, err = repo.GetByID(context.Background(), site.ID)

	if err != nil {
		t.Fatalf("не удалось получить сайт: %v", err)
	}

	if updatedSite.IsAvailable.Bool {
		t.Error("ожидали доступность false")
	}
}

func TestSiteRepository_UpdateAvailability_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewSiteRepository(db)

	err := repo.UpdateAvailability(
		context.Background(),
		-1,
		true,
	)

	if !errors.Is(err, apperrors.ErrSiteNotFound) {
		t.Errorf("ожидали ErrSiteNotFound, получили: %v", err)
	}
}
