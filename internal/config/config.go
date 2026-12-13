package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// MinJWTSecretLength is the shortest JWT_SECRET the server accepts:
// 32 bytes is the key size HS256 is designed for.
const MinJWTSecretLength = 32

// DefaultCORSOrigin is the Vite dev server, allowed when CORS_ORIGINS is unset.
const DefaultCORSOrigin = "http://localhost:5173"

type Config struct {
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	CORSOrigins []string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("ошибка загрузки .env: %w", err)
	}

	cfg := &Config{
		DBHost:      os.Getenv("DB_HOST"),
		DBPort:      os.Getenv("DB_PORT"),
		DBUser:      os.Getenv("DB_USER"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DBName:      os.Getenv("DB_NAME"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		CORSOrigins: ParseOrigins(os.Getenv("CORS_ORIGINS")),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate refuses settings the server must not start with.
func (c *Config) Validate() error {
	if len(c.JWTSecret) < MinJWTSecretLength {
		return fmt.Errorf(
			"JWT_SECRET должен быть не короче %d символов: без него любой может подписать токен сам",
			MinJWTSecretLength,
		)
	}

	return nil
}

// ParseOrigins splits a comma-separated CORS_ORIGINS value. An empty value
// allows only the local Vite dev server.
func ParseOrigins(value string) []string {
	var origins []string

	for _, origin := range strings.Split(value, ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return []string{DefaultCORSOrigin}
	}

	return origins
}
