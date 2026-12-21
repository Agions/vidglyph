package service

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const maxLogFileBytes = 5 * 1024 * 1024

// InitLogger initializes structured JSON logging to stderr and ~/.vidglyph/logs/vidglyph.log.
func InitLogger() func() {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return func() {}
	}
	logDir := filepath.Join(home, ".vidglyph", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return func() {}
	}
	logPath := filepath.Join(logDir, "vidglyph.log")
	if info, statErr := os.Stat(logPath); statErr == nil && info.Size() > maxLogFileBytes {
		_ = os.Rename(logPath, logPath+".bak")
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return func() {}
	}
	handler := slog.NewJSONHandler(io.MultiWriter(os.Stderr, f), &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))
	return func() {
		_ = f.Close()
	}
}
