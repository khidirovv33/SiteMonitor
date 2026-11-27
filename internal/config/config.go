package config

import (
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	fmt.Printf("DB_USER=%q DB_HOST=%q DB_PASSWORD пустой=%v\n",
		os.Getenv("DB_USER"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PASSWORD") == "",
	)

	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("ошибка загрузки .env: %w", err)
	}

	cfg := &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}
	fmt.Printf("Хеш пароля в Go: %x\n", sha256.Sum256([]byte(cfg.DBPassword)))
	fmt.Printf("Длина DB_PASSWORD в Go: %d символов\n", len(cfg.DBPassword))

	return cfg, nil
}
