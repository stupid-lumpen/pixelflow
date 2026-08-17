// Package config reads environment variables and sets up processor server settings
package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL string
	RedisURL    string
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
		db := 0

		redisURL = fmt.Sprintf(
			"redis://:%s@%s:%s/%d", host, port, password, db,
		)
	}

	return &Config{
		DatabaseURL: dbURL,
		RedisURL:    redisURL,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
