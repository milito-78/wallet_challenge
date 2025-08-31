package configs

import "fmt"

type RabbitMqConfig struct {
	Host     string `env:"RABBITMQ_HOST" envDefault:"localhost"`
	User     string `env:"RABBITMQ_USER" envDefault:"guest"`
	Password string `env:"RABBITMQ_PASSWORD" envDefault:"guest"`
	Port     string `env:"RABBITMQ_PORT" envDefault:"5672"`
	Vhost    string `env:"RABBITMQ_VHOST" envDefault:"/"`
	WCount   int    `env:"RABBITMQ_WORKERS_COUNT" envDefault:"1"`
}

func (r RabbitMqConfig) Uri() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", r.User, r.Password, r.Host, r.Port)
}
