package pkg

import (
	"context"
	"errors"
	"log/slog"

	"github.com/milito-78/wallet_challenge/configs"

	"github.com/getsentry/sentry-go"
)

func InitSentry(ctx context.Context, cfg configs.Config) {
	logger := GetLoggerFromContext(ctx)
	tracesSampleRate := 0.5

	err := sentry.Init(sentry.ClientOptions{
		// Either set your DSN here or set the SENTRY_DSN environment variable.
		Dsn: cfg.Sentry.DSN,
		// Either set environment and release here or set the SENTRY_ENVIRONMENT
		// and SENTRY_RELEASE environment variables.
		Environment: cfg.App.Env,
		Release:     cfg.App.ServiceFullName(),
		// Enable printing of SDK debug messages.
		// Useful when getting started or trying to figure something out.
		Debug: cfg.App.Debug,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// Here you can inspect/modify events before they are sent.
			// Returning nil drops the event.

			if errors.Is(hint.OriginalException, context.Canceled) {
				return nil
			}

			event.Modules = nil

			if cfg.App.Env == configs.DevelopmentEnv {
				logger.Info("before send event. ID: [%s]", slog.String("event_id", string(event.EventID)))
			}

			return event
		},

		// We recommend adjusting this value in production,
		TracesSampleRate: tracesSampleRate,
		AttachStacktrace: true,
		EnableTracing:    cfg.Sentry.EnableTracing,
	})

	if err != nil {
		panic(err)
	}
}
