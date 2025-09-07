package connections

import (
	"context"
	"time"

	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/wagslane/go-rabbitmq"
)

func NewRabbitMQConnection(ctx context.Context, config configs.RabbitMqConfig) (conn *rabbitmq.Conn, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "func@NewRabbitMQConnection")
	)
	conn, err = rabbitmq.NewConn(
		config.Uri(),
		rabbitmq.WithConnectionOptionsConfig(
			rabbitmq.Config{
				Vhost:     config.Vhost,
				Heartbeat: 10 * time.Second,
			},
		),
	)
	if err != nil {
		logger.Error("rabbitMQ connection error has occurred!", "err", err)
		return nil, err
	}

	return conn, nil
}

func CloseRabbitMQConnection(ctx context.Context, rabbitMQConn *rabbitmq.Conn) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "func@CloseRabbitMQConnection")
	logger.Info("Shutting down Rabbitmq")

	if rabbitMQConn == nil {
		logger.Info("No RabbitMQ connection to close")
		return
	}

	logger.Info("Closing RabbitMQ connection")
	err := rabbitMQConn.Close()
	if err != nil {
		logger.Error("rabbitMQ connection close error", "err", err)
	}
}
