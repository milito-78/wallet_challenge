package configs

import "time"

type MysqlConfig struct {
	Host                   string        `env:"DB_HOST" envDefault:"127.0.0.1"`
	Port                   string        `env:"DB_PORT" envDefault:"3306"`
	Name                   string        `env:"DB_DATABASE"`
	User                   string        `env:"DB_USERNAME" envDefault:"root"`
	Password               string        `env:"DB_PASSWORD"`
	MaxOpenConnectionCount int           `env:"DB_MAX_OPEN_CONNECTION_COUNT" envDefault:"10"`
	MaxIdleConnectionCount int           `env:"DB_MAX_IDLE_CONNECTION_COUNT" envDefault:"10"`
	MaxLifeTimeMinute      time.Duration `env:"DB_MAX_LIFE_CONNECTION_MINUTE" envDefault:"5m"`
	MaxIdleTimeMinute      time.Duration `env:"DB_MAX_IDLE_CONNECTION_MINUTE" envDefault:"3m"`
}
