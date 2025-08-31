package pkg

import (
	"context"
	"log/slog"
	"os"
)

type ctxLogger struct{}

func ContextWithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

func GetLoggerFromContext(ctx context.Context) *slog.Logger {
	var logger *slog.Logger
	var ok bool

	logger, ok = ctx.Value(ctxLogger{}).(*slog.Logger)

	if !ok {
		logger = slog.Default()
		logger.Warn("Failed to get logger from context")
	}

	return logger
}

func NewLogger(appName string, level slog.Level) *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	logger = logger.With("app", appName)
	slog.SetDefault(logger)
	return logger
}
