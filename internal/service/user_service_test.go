package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type MockUserRepository struct {
	user  *model.User
	users []model.User
	err   error
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	m.user = user
	return m.err
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	return m.user, m.err
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return m.user, m.err
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	m.user = user
	return m.err
}

func (m *MockUserRepository) Delete(ctx context.Context, id int64) error {
	return m.err
}

// CREATE

func TestUserService_Create(t *testing.T) {
	repo := &MockUserRepository{}
	service := NewUserService(repo, "test-secret")

	input := &model.RegisterInput{
		Email:    "test@example.com",
		Password: "password123",
	}

	err := service.Create(context.Background(), input)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if repo.user == nil {
		t.Fatal("репозиторий не получил пользователя")
	}

	if repo.user.Email != input.Email {
		t.Errorf("ожидали email %s, получили %s", input.Email, repo.user.Email)
	}

	if repo.user.PasswordHash == input.Password {
		t.Error("пароль сохранён без хеширования")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(repo.user.PasswordHash),
		[]byte(input.Password),
	)

	if err != nil {
		t.Error("хеш пароля не прошёл проверку")
	}
}

func TestUserService_Create_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	input := &model.RegisterInput{
		Email:    "test@example.com",
		Password: "password123",
	}

	err := service.Create(context.Background(), input)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func TestUserService_Create_InvalidPasswordLength(t *testing.T) {
	repo := &MockUserRepository{}
	service := NewUserService(repo, "test-secret")

	input := &model.RegisterInput{
		Email:    "test@example.com",
		Password: strings.Repeat("a", 73),
	}

	err := service.Create(context.Background(), input)

	if err == nil {
		t.Fatal("ожидали ошибку для пароля длиннее 72 байт")
	}

	if repo.user != nil {
		t.Error("репозиторий не должен получать пользователя")
	}
}

// GET BY ID

func TestUserService_GetByID(t *testing.T) {
	repo := &MockUserRepository{
		user: &model.User{
			ID:    1,
			Email: "test@example.com",
		},
	}

	service := NewUserService(repo, "test-secret")

	user, err := service.GetByID(context.Background(), 1)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("ожидали ID 1, получили %d", user.ID)
	}
}

func TestUserService_GetByID_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	_, err := service.GetByID(context.Background(), 1)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

// GET BY EMAIL

func TestUserService_GetByEmail(t *testing.T) {
	repo := &MockUserRepository{
		user: &model.User{
			ID:    1,
			Email: "test@example.com",
		},
	}

	service := NewUserService(repo, "test-secret")

	user, err := service.GetByEmail(context.Background(), "test@example.com")

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if user.Email != "test@example.com" {
		t.Errorf("неверный email: %s", user.Email)
	}
}

func TestUserService_GetByEmail_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	_, err := service.GetByEmail(context.Background(), "test@example.com")

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

// UPDATE

func TestUserService_Update(t *testing.T) {
	repo := &MockUserRepository{}
	service := NewUserService(repo, "test-secret")

	user := &model.User{
		ID:    1,
		Email: "updated@example.com",
	}

	err := service.Update(context.Background(), user)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if repo.user != user {
		t.Error("репозиторий не получил пользователя")
	}
}

func TestUserService_Update_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	user := &model.User{ID: 1}

	err := service.Update(context.Background(), user)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

// DELETE

func TestUserService_Delete(t *testing.T) {
	repo := &MockUserRepository{}
	service := NewUserService(repo, "test-secret")

	err := service.Delete(context.Background(), 1)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}
}

func TestUserService_Delete_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	err := service.Delete(context.Background(), 1)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

// LOGIN

func TestUserService_Login(t *testing.T) {
	password := "password123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		t.Fatal(err)
	}

	repo := &MockUserRepository{
		user: &model.User{
			ID:           1,
			Email:        "test@example.com",
			PasswordHash: string(hash),
		},
	}

	service := NewUserService(repo, "test-secret")

	input := &model.LoginInput{
		Email:    "test@example.com",
		Password: password,
	}

	user, token, err := service.Login(context.Background(), input)

	if err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("ожидали ID 1, получили %d", user.ID)
	}

	if token == "" {
		t.Error("JWT-токен не должен быть пустым")
	}
}

func TestUserService_Login_UserNotFound(t *testing.T) {
	repo := &MockUserRepository{
		err: apperrors.ErrUserNotFound,
	}

	service := NewUserService(repo, "test-secret")

	input := &model.LoginInput{
		Email:    "unknown@example.com",
		Password: "password123",
	}

	user, token, err := service.Login(context.Background(), input)

	if !errors.Is(err, apperrors.ErrInvalidCredentials) {
		t.Errorf("ожидали ErrInvalidCredentials, получили %v", err)
	}

	if user != nil {
		t.Error("пользователь должен быть nil")
	}

	if token != "" {
		t.Error("токен должен быть пустым")
	}
}

func TestUserService_Login_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &MockUserRepository{err: expectedErr}
	service := NewUserService(repo, "test-secret")

	input := &model.LoginInput{
		Email:    "test@example.com",
		Password: "password123",
	}

	_, _, err := service.Login(context.Background(), input)

	if !errors.Is(err, expectedErr) {
		t.Errorf("ожидали ошибку %v, получили %v", expectedErr, err)
	}
}

func TestUserService_Login_WrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte("correct-password"),
		bcrypt.DefaultCost,
	)

	if err != nil {
		t.Fatal(err)
	}

	repo := &MockUserRepository{
		user: &model.User{
			ID:           1,
			Email:        "test@example.com",
			PasswordHash: string(hash),
		},
	}

	service := NewUserService(repo, "test-secret")

	input := &model.LoginInput{
		Email:    "test@example.com",
		Password: "wrong-password",
	}

	user, token, err := service.Login(context.Background(), input)

	if !errors.Is(err, apperrors.ErrInvalidCredentials) {
		t.Errorf("ожидали ErrInvalidCredentials, получили %v", err)
	}

	if user != nil {
		t.Error("пользователь должен быть nil")
	}

	if token != "" {
		t.Error("токен должен быть пустым")
	}
}

func TestUserService_Login_InvalidPasswordHash(t *testing.T) {
	repo := &MockUserRepository{
		user: &model.User{
			ID:           1,
			Email:        "test@example.com",
			PasswordHash: "invalid-hash",
		},
	}

	service := NewUserService(repo, "test-secret")

	input := &model.LoginInput{
		Email:    "test@example.com",
		Password: "password123",
	}

	_, _, err := service.Login(context.Background(), input)

	if !errors.Is(err, apperrors.ErrInvalidCredentials) {
		t.Errorf("ожидали ErrInvalidCredentials, получили %v", err)
	}
}
