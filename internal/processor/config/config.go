// Package config reads environment variables and sets up processor server settings
package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL string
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

	return &Config{
		DatabaseURL: dbURL,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
