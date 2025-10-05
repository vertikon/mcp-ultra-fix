package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func (l *Logger) Sync() error {
	// slog doesn't have Sync, so this is a no-op for compatibility
	return nil
}

func (l *Logger) Fatal(msg string, args ...any) {
	l.Logger.Error(msg, args...)
	os.Exit(1)
}

func New() *Logger {
	return &Logger{
		Logger: slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})),
	}
}

func NewProduction() (*slog.Logger, error) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	return slog.New(handler), nil
}

func NewDevelopment() (*slog.Logger, error) {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	return slog.New(handler), nil
}

func Default() *Logger {
	return New()
}

// NewLogger creates a new logger with error return for compatibility
func NewLogger() (*Logger, error) {
	return New(), nil
}
