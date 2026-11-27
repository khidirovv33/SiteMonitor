package service

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/auth"
	"sitemonitor/internal/model"
)

type UserService struct {
	repository UserRepository
	jwtSecret  string
}

func NewUserService(repo UserRepository, jwtSecret string) *UserService {
	return &UserService{
		repository: repo,
		jwtSecret:  jwtSecret,
	}
}

func (s *UserService) Create(ctx context.Context, input *model.RegisterInput) error {

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return fmt.Errorf("не удалось захешировать пароль: %w", err)
	}

	user := &model.User{
		Email:        input.Email,
		PasswordHash: string(hash),
	}
	return s.repository.Create(ctx, user)
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return s.repository.GetByEmail(ctx, email)
}

func (s *UserService) Update(ctx context.Context, user *model.User) error {
	return s.repository.Update(ctx, user)
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	return s.repository.Delete(ctx, id)
}

func (s *UserService) Login(ctx context.Context, input *model.LoginInput) (*model.User, string, error) {

	user, err := s.repository.GetByEmail(ctx, input.Email)
	if errors.Is(err, apperrors.ErrUserNotFound) {
		return nil, "", apperrors.ErrInvalidCredentials
	}

	if err != nil {
		return nil, "", fmt.Errorf("ошибка получения пользователя: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	)
	if err != nil {
		return nil, "", apperrors.ErrInvalidCredentials
	}

	tokenString, err := auth.GenerateToken(user.ID, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("не удалось создать JWT: %w", err)
	}

	return user, tokenString, nil

}
