package logger

import (
	"log/slog"
	"os"
)

func NewLogger(env string) *slog.Logger {
	var level slog.Level
	if env == "development" {
		level = slog.LevelDebug
	} else {
		level = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
	return logger
}
