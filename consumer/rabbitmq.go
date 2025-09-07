package consumer

import (
	"context"

	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/wagslane/go-rabbitmq"
)

type RabbitmqConsumer struct {
	conn     *rabbitmq.Conn
	consumer *rabbitmq.Consumer
	queue    QueueName
	group    ExchangeName
	handler  Handler
}

func NewRabbitmqConsumer(
	conn *rabbitmq.Conn,
	queue QueueName,
	group ExchangeName,
	handler Handler,
) Consumer {
	return &RabbitmqConsumer{conn: conn, queue: queue, group: group, handler: handler}
}

func (k RabbitmqConsumer) Consume(ctx context.Context) (err error) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "RabbitmqConsumer.Consume")
	k.consumer, err = rabbitmq.NewConsumer(k.conn, string(k.queue),
		rabbitmq.WithConsumerOptionsLogging,
		rabbitmq.WithConsumerOptionsQueueDurable,
		rabbitmq.WithConsumerOptionsExchangeName(string(k.group)),
		rabbitmq.WithConsumerOptionsConsumerAutoAck(false),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
		rabbitmq.WithConsumerOptionsExchangeKind("x-delayed-message"),
		rabbitmq.WithConsumerOptionsExchangeArgs(map[string]interface{}{
			"x-delayed-type": "direct",
		}),
		rabbitmq.WithConsumerOptionsRoutingKey(string(k.queue)),
	)
	if err != nil {
		return err
	}

	err = k.consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
		ack, handleErr := k.handler(ctx, d.Body)
		if handleErr != nil {
			logger.Error("error during handle read message", "err", err, "body", d.Body, "delivered_message", d)
		}
		if ack {
			return rabbitmq.Ack
		}
		return rabbitmq.NackDiscard
	})

	if err != nil {
		k.consumer.CloseWithContext(ctx)
		return err
	}

	<-ctx.Done()
	logger.Info("context cancelled, stopping consumer")
	return
}

func (k RabbitmqConsumer) Ack(ctx context.Context, message any) error {
	return errors.New("rabbit doesn't support message commit")
}

func (k RabbitmqConsumer) Close(ctx context.Context) error {
	if k.consumer != nil {
		k.consumer.CloseWithContext(ctx)
	}
	return nil
}
