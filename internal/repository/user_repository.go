package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"sitemonitor/internal/apperrors"
	"sitemonitor/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: email=%s", apperrors.ErrEmailAlreadyExists, user.Email)
		}

		return fmt.Errorf("не удалось создать пользователя: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {

	query := `
		SELECT id, email, password_hash, created_at
        FROM users
        WHERE id = $1;
	`
	user := &model.User{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, id)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось получить пользователя: %w", err)
	}
	return user, nil

}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {

	query := `
		SELECT id, email, password_hash, created_at
        FROM users
        WHERE email = $1;
	`

	user := &model.User{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: email=%s", apperrors.ErrUserNotFound, email)
	}

	if err != nil {
		return nil, fmt.Errorf("не удалось получить пользователя по email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE users
		SET email = $1, password_hash = $2
		WHERE id = $3;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("не удалось обновить пользователя: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось проверить обновлённые строки: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, user.ID)
	}

	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить пользователя: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось проверить удалённые строки: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: id=%d", apperrors.ErrUserNotFound, id)
	}

	return nil
}
