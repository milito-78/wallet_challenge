package configs

import (
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

const (
	TestEnv        string = "test"
	LocalEnv       string = "local"
	DevelopmentEnv string = "development"
	ProductionEnv  string = "production"
)

type AppConfig struct {
	Name    string `env:"APP_NAME" envDefault:"Wallet"`
	Env     string `env:"APP_ENV" envDefault:"development"`
	Release string `env:"APP_RELEASE" envDefault:"latest"`
	Debug   bool   `env:"APP_DEBUG" envDefault:"true"`
}

func (a *AppConfig) IsTesting() bool {
	return a.Env == TestEnv
}

func (a *AppConfig) IsLocal() bool {
	return a.Env == LocalEnv
}

func (a *AppConfig) IsProduction() bool {
	return a.Env == ProductionEnv
}

func (a *AppConfig) IsDevelopment() bool {
	return a.Env == DevelopmentEnv
}

func (a *AppConfig) GetLevel() slog.Level {
	if a.Debug {
		return slog.LevelDebug
	}
	return slog.LevelWarn
}

func (a *AppConfig) ServiceFullName() string {
	return fmt.Sprintf("%s@%s", a.Name, a.Release)
}

type Config struct {
	App      AppConfig
	Http     HttpConfig
	Mysql    MysqlConfig
	Redis    RedisConfig
	Sentry   SentryConfig
	Rabbitmq RabbitMqConfig
}

func LoadEnvFile(name string) Config {
	cfg := Config{}
	err := godotenv.Load(name)
	if err != nil {
		fmt.Printf("can not find the %s file\n", name)
	}

	if err = env.Parse(&cfg); err != nil {
		fmt.Printf("parsing configuration error: %v \n", err)
	}

	return cfg
}
