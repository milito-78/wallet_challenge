package configs

type SentryConfig struct {
	DSN           string `env:"SENTRY_DSN"`
	EnableTracing bool   `env:"SENTRY_ENABLE_TRACING" envDefault:"false"`
}
