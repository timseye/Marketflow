package logger

import (
	"log/slog"
	"os"
)

var (
	defaultLogger *slog.Logger
	currentLevel  = slog.LevelInfo
	currentFormat = "text"
)

// init initializes the default logger
func init() {
	rebuildLogger()
}

// SetLevel sets the logging level
func SetLevel(level string) {
	switch level {
	case "debug":
		currentLevel = slog.LevelDebug
	case "info":
		currentLevel = slog.LevelInfo
	case "warn":
		currentLevel = slog.LevelWarn
	case "error":
		currentLevel = slog.LevelError
	default:
		currentLevel = slog.LevelInfo
	}

	rebuildLogger()
}

// SetFormat sets the logging format
func SetFormat(format string) {
	if format != "json" {
		currentFormat = "text"
	} else {
		currentFormat = "json"
	}

	rebuildLogger()
}

// GetLogger returns the shared structured logger
func GetLogger() *slog.Logger {
	return defaultLogger
}

func Info(msg string, args ...any) {
	defaultLogger.Info(msg, args...)
}

func Debug(msg string, args ...any) {
	defaultLogger.Debug(msg, args...)
}

func Warn(msg string, args ...any) {
	defaultLogger.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	defaultLogger.Error(msg, args...)
}

func Fatal(msg string, args ...any) {
	defaultLogger.Error(msg, args...)
	os.Exit(1)
}

func rebuildLogger() {
	opts := &slog.HandlerOptions{Level: currentLevel}

	var handler slog.Handler
	if currentFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	defaultLogger = slog.New(handler)
}
