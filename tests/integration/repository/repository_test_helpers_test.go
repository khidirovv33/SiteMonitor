package repository_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}

	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("ошибка разбора DSN: %v", err)
	}

	if cfg.Database != "sitemonitor_test" {
		t.Fatalf("тесты запрещены для базы %q", cfg.Database)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("ошибка открытия БД: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("не удалось подключиться к тестовой БД: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}
