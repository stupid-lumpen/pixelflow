// Package config reads environment variables and sets up application settings
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

type Config struct {
	HOST         string
	Port         string
	Environment  string
	MaxBodyBytes int64
}

func Load() *Config {
	return &Config{
		HOST:         getEnv("HTTP_HOST", "0.0.0.0"),
		Port:         getEnv("HTTP_PORT", "8080"),
		Environment:  getEnv("ENV", "development"),
		MaxBodyBytes: getEnvAsInt64("MAX_BODY_BYTES", 15<<20),
	}
}

func getEnv(key string, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}

func getEnvAsInt64(key string, fallback int64) int64 {
	valueStr := getEnv(key, "")

	if valueStr == "" {
		return fallback
	}

	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		slog.Warn("invalid env var, using fallback",
			slog.Any("error", err))
		return fallback
	}

	return value
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%s", c.HOST, c.Port)
}
