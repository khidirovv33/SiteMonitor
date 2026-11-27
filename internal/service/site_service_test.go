package service

import (
	"context"
	"errors"
	"testing"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type MockSiteRepository struct {
	site  *model.Site
	sites []model.Site
	err   error
}

func (m *MockSiteRepository) Update(ctx context.Context, site *model.Site) error {
	m.site = site
	return m.err
}

func (m *MockSiteRepository) Create(ctx context.Context, site *model.Site) error {
	m.site = site
	return m.err
}

func (m *MockSiteRepository) GetByID(ctx context.Context, id int) (*model.Site, error) {
	return m.site, m.err
}

func (m *MockSiteRepository) Delete(ctx context.Context, id int) error {
	return m.err
}

func (m *MockSiteRepository) GetAllByUserID(ctx context.Context, userID int) ([]model.Site, error) {
	return m.sites, m.err
}

func (m *MockSiteRepository) GetAllSites(ctx context.Context) ([]model.Site, error) {
	return m.sites, m.err
}

func (m *MockSiteRepository) UpdateAvailability(ctx context.Context, siteID int, isAvailable bool) error {
	return m.err
}

func TestSiteService_Update_TrimsName(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://google.com",
	}

	newName := "  Google Updated  "

	request := model.UpdateSiteRequest{
		Name: &newName,
	}

	err := siteService.Update(context.Background(), site, request)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if site.Name != "Google Updated" {
		t.Errorf("ожидали имя Google Updated, получили: %s", site.Name)
	}

	if repo.site != site {
		t.Error("ожидали, что обновлённый сайт будет передан в репозиторий")
	}
}

func TestSiteService_Update_EmptyName(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://google.com",
	}

	emptyName := "   "

	request := model.UpdateSiteRequest{
		Name: &emptyName,
	}

	err := siteService.Update(context.Background(), site, request)

	if err != apperrors.ErrEmptySiteName {
		t.Fatalf("ожидали ErrEmptySiteName, получили: %v", err)
	}

	if repo.site != nil {
		t.Error("репозиторий не должен вызываться при пустом названии")
	}

}

func TestSiteService_Update_EmptyURL(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://google.com",
	}

	emptyURL := "   "

	request := model.UpdateSiteRequest{
		URL: &emptyURL,
	}

	err := siteService.Update(context.Background(), site, request)

	if err != apperrors.ErrEmptySiteURL {
		t.Fatalf("ожидали ErrEmptySiteURL, получили: %v", err)
	}

	if repo.site != nil {
		t.Error("репозиторий не должен вызываться при пустом URL")
	}

}

func TestSiteService_Update_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://google.com",
	}

	newName := "Google Updated"

	request := model.UpdateSiteRequest{
		Name: &newName,
	}

	err := siteService.Update(context.Background(), site, request)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, но получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_Create(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	site := &model.Site{
		UserID: 1,
		Name:   "Google",
		URL:    "https://google.com",
	}

	err := siteService.Create(context.Background(), site)

	if err != nil {
		t.Fatalf("не ожидали ошибку при создании сайта, получили: %v", err)
	}

	if repo.site != site {
		t.Error("репозиторий не получил созданный сайт")
	}
}

func TestSiteService_Create_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	site := &model.Site{
		UserID: 1,
		Name:   "Google",
		URL:    "https://google.com",
	}

	err := siteService.Create(context.Background(), site)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, но получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}

}

func TestSiteService_GetByID(t *testing.T) {
	expectedSite := &model.Site{
		ID:     1,
		UserID: 1,
		Name:   "Google",
		URL:    "https://google.com",
	}

	repo := &MockSiteRepository{
		site: expectedSite,
	}

	siteService := NewSiteService(repo)

	site, err := siteService.GetByID(context.Background(), 1)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if site.ID != expectedSite.ID {
		t.Errorf("ожидали ID %d, получили %d", expectedSite.ID, site.ID)
	}

	if site.Name != expectedSite.Name {
		t.Errorf("ожидали имя %s, получили %s", expectedSite.Name, site.Name)
	}
}

func TestSiteService_GetByID_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	_, err := siteService.GetByID(context.Background(), 1)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_Delete(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	err := siteService.Delete(context.Background(), 1)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}
}

func TestSiteService_Delete_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	err := siteService.Delete(context.Background(), 1)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_GetAllByUserID(t *testing.T) {
	expectedSites := []model.Site{
		{ID: 1, UserID: 1, Name: "Google", URL: "https://google.com"},
		{ID: 2, UserID: 1, Name: "YouTube", URL: "https://youtube.com"},
	}

	repo := &MockSiteRepository{
		sites: expectedSites,
	}

	siteService := NewSiteService(repo)

	sites, err := siteService.GetAllByUserID(context.Background(), 1)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if len(sites) != 2 {
		t.Fatalf("ожидали 2 сайта, получили: %d", len(sites))
	}

	if sites[0].Name != "Google" {
		t.Errorf("ожидали Google, получили: %s", sites[0].Name)
	}
}

func TestSiteService_GetAllByUserID_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	_, err := siteService.GetAllByUserID(context.Background(), 1)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_GetAllSites(t *testing.T) {
	expectedSites := []model.Site{
		{ID: 1, UserID: 1, Name: "Google", URL: "https://google.com"},
		{ID: 2, UserID: 2, Name: "YouTube", URL: "https://youtube.com"},
	}

	repo := &MockSiteRepository{
		sites: expectedSites,
	}

	siteService := NewSiteService(repo)

	sites, err := siteService.GetAllSites(context.Background())

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}

	if len(sites) != 2 {
		t.Fatalf("ожидали 2 сайта, получили: %d", len(sites))
	}

	if sites[1].Name != "YouTube" {
		t.Errorf("ожидали YouTube, получили: %s", sites[1].Name)
	}
}

func TestSiteService_GetAllSites_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	_, err := siteService.GetAllSites(context.Background())

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_UpdateAvailability(t *testing.T) {
	repo := &MockSiteRepository{}
	siteService := NewSiteService(repo)

	err := siteService.UpdateAvailability(context.Background(), 1, true)

	if err != nil {
		t.Fatalf("не ожидали ошибку, получили: %v", err)
	}
}

func TestSiteService_UpdateAvailability_RepositoryError(t *testing.T) {
	repo := &MockSiteRepository{
		err: errors.New("database error"),
	}

	siteService := NewSiteService(repo)

	err := siteService.UpdateAvailability(context.Background(), 1, false)

	if err == nil {
		t.Fatal("ожидали ошибку репозитория, получили nil")
	}

	if err.Error() != "database error" {
		t.Errorf("ожидали database error, получили: %v", err)
	}
}

func TestSiteService_Update_NoFields(t *testing.T) {
	repo := &MockSiteRepository{}
	service := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://google.com",
	}

	request := model.UpdateSiteRequest{}

	err := service.Update(context.Background(), site, request)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if site.Name != "Google" {
		t.Errorf("имя изменилось: %s", site.Name)
	}

	if site.URL != "https://google.com" {
		t.Errorf("URL изменился: %s", site.URL)
	}

	if repo.site != site {
		t.Error("репозиторий не получил сайт")
	}
}

func TestSiteService_Update_TrimsURL(t *testing.T) {
	repo := &MockSiteRepository{}
	service := NewSiteService(repo)

	site := &model.Site{
		ID:   1,
		Name: "Google",
		URL:  "https://old.com",
	}

	newURL := "  https://google.com  "

	request := model.UpdateSiteRequest{
		URL: &newURL,
	}

	err := service.Update(context.Background(), site, request)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if site.URL != "https://google.com" {
		t.Errorf("ожидали https://google.com, получили: %s", site.URL)
	}

	if repo.site != site {
		t.Error("репозиторий не получил сайт")
	}
}
