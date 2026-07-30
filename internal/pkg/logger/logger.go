// Package logger provides single logger for the whole system
package logger

import (
	"log/slog"
	"os"
)

func Init() *slog.Logger {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	return log
}
