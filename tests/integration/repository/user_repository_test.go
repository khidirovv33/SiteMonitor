package repository_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
	"sitemonitor/internal/repository"
)

func testEmail(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
}

func TestUserRepository_Create(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	t.Cleanup(func() {
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email)
	})

	user := &model.User{
		Email:        email,
		PasswordHash: "test-hash",
	}

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("ошибка создания пользователя: %v", err)
	}

	if user.ID == 0 {
		t.Error("ожидали автоматически созданный ID")
	}

	if user.CreatedAt.IsZero() {
		t.Error("ожидали заполненный CreatedAt")
	}
}

func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	t.Cleanup(func() {
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email)
	})

	first := &model.User{
		Email:        email,
		PasswordHash: "hash-1",
	}

	if err := repo.Create(context.Background(), first); err != nil {
		t.Fatal(err)
	}

	second := &model.User{
		Email:        email,
		PasswordHash: "hash-2",
	}

	err := repo.Create(context.Background(), second)

	if !errors.Is(err, apperrors.ErrEmailAlreadyExists) {
		t.Fatalf("ожидали ErrEmailAlreadyExists, получили: %v", err)
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	t.Cleanup(func() {
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email)
	})

	created := &model.User{
		Email:        email,
		PasswordHash: "test-hash",
	}

	if err := repo.Create(context.Background(), created); err != nil {
		t.Fatal(err)
	}

	user, err := repo.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("ошибка получения пользователя: %v", err)
	}

	if user.Email != email {
		t.Errorf("ожидали email %s, получили %s", email, user.Email)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	_, err := repo.GetByID(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("ожидали ErrUserNotFound, получили: %v", err)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	t.Cleanup(func() {
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email)
	})

	created := &model.User{
		Email:        email,
		PasswordHash: "test-hash",
	}

	if err := repo.Create(context.Background(), created); err != nil {
		t.Fatal(err)
	}

	user, err := repo.GetByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("ошибка получения пользователя: %v", err)
	}

	if user.ID != created.ID {
		t.Errorf("ожидали ID %d, получили %d", created.ID, user.ID)
	}
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	_, err := repo.GetByEmail(context.Background(), testEmail(t))

	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("ожидали ErrUserNotFound, получили: %v", err)
	}
}

func TestUserRepository_Update(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	t.Cleanup(func() {
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email)
		db.ExecContext(context.Background(),
			"DELETE FROM users WHERE email = $1", email+"-updated")
	})

	user := &model.User{
		Email:        email,
		PasswordHash: "old-hash",
	}

	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatal(err)
	}

	user.Email = email + "-updated"
	user.PasswordHash = "new-hash"

	if err := repo.Update(context.Background(), user); err != nil {
		t.Fatalf("ошибка обновления пользователя: %v", err)
	}

	updated, err := repo.GetByID(context.Background(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Email != user.Email {
		t.Errorf("ожидали email %s, получили %s", user.Email, updated.Email)
	}

	if updated.PasswordHash != user.PasswordHash {
		t.Error("пароль не был обновлён")
	}
}

func TestUserRepository_Update_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	user := &model.User{
		ID:           -1,
		Email:        testEmail(t),
		PasswordHash: "test-hash",
	}

	err := repo.Update(context.Background(), user)

	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("ожидали ErrUserNotFound, получили: %v", err)
	}
}

func TestUserRepository_Delete(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	email := testEmail(t)

	user := &model.User{
		Email:        email,
		PasswordHash: "test-hash",
	}

	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(context.Background(), user.ID); err != nil {
		t.Fatalf("ошибка удаления пользователя: %v", err)
	}

	_, err := repo.GetByID(context.Background(), user.ID)

	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("ожидали ErrUserNotFound после удаления, получили: %v", err)
	}
}

func TestUserRepository_Delete_NotFound(t *testing.T) {
	db := openTestDB(t)
	repo := repository.NewUserRepository(db)

	err := repo.Delete(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrUserNotFound) {
		t.Fatalf("ожидали ErrUserNotFound, получили: %v", err)
	}
}
