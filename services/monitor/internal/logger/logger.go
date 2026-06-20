// Package logger, uygulama genelinde kullanilan yapilandirilmis (structured)
// slog logger'ini uretir. Standart kutuphane disinda bagimlilik gerektirmez.
package logger

import (
	"log/slog"
	"os"
	"strings"
)

// New, verilen seviye ("debug"|"info"|"warn"|"error") icin bir slog.Logger doner.
func New(level string) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(level),
	})
	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
