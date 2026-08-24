// Package config reads environment variables and sets up processor server settings
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
	BaseDir     string
}

func Load() *Config {
	dbURL := os.Getenv("POSTGRES_URL")

	if dbURL == "" {
		host := getEnv("POSTGRES_HOST", "localhost")
		port := getEnv("POSTGRES_PORT", "5432")
		user := getEnv("POSTGRES_USER", "pixflow")
		pass := getEnv("POSTGRES_PASSWORD", "secretpassword")
		name := getEnv("POSTGRES_DB", "pixflow_db")
		ssl := getEnv("POSTGRES_SSLMODE", "disable")

		dbURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			user, pass, host, port, name, ssl,
		)
	}

	redisURL := os.Getenv("REDIS_URL")

	if redisURL == "" {
		host := getEnv("REDIS_HOST", "localhost")
		port := getEnv("REDIS_PORT", "6379")
		password := getEnv("REDIS_PASSWORD", "secretpassword")
		db := getEnvAsInt("REDIS_DB", 0)

		if db < 0 || db > 15 {
			slog.Warn("REDIS_DB should be between 0 and 15",
				slog.Int("passed value", db))
			db = 0
		}

		redisURL = fmt.Sprintf(
			"redis://:%s@%s:%s/%d", password, host, port, db,
		)
	}

	baseDir := getEnv("BASE_DIR", "./uploads")

	return &Config{
		DatabaseURL: dbURL,
		RedisURL:    redisURL,
		BaseDir:     baseDir,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	valueStr := getEnv(key, "")

	if valueStr == "" {
		return fallback
	}

	value, err := strconv.ParseInt(valueStr, 10, 0)
	if err != nil {
		slog.Warn("invalid env var, using fallback",
			slog.Any("error", err))
		return fallback
	}

	return int(value)
}
