package configs

import (
	"log/slog"
)

type LoggerConfig struct {
	Debug bool `env:"APP_DEBUG" envDefault:"true"`
}

func (l *LoggerConfig) GetLevel() slog.Level {
	if l.Debug {
		return slog.LevelDebug
	}
	return slog.LevelWarn
}
