package consumer

import (
	"context"

	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/consumer/handlers"
	"github.com/milito-78/wallet_challenge/infrastructure/connections"
	"github.com/milito-78/wallet_challenge/pkg"
)

type Engine struct {
	config      configs.Config
	handlers    *handlers.Handler
	handlersMap map[QueueName]map[ExchangeName]Handler
	consumers   map[QueueName]map[ExchangeName]Consumer
}

func NewEngine(config configs.Config, handlers *handlers.Handler) *Engine {
	return &Engine{
		config:      config,
		handlers:    handlers,
		handlersMap: make(map[QueueName]map[ExchangeName]Handler),
		consumers:   make(map[QueueName]map[ExchangeName]Consumer),
	}
}

func (e *Engine) AddHandler(queue QueueName, exchange ExchangeName, handler Handler) {
	if _, ok := e.handlersMap[queue]; !ok {
		e.handlersMap[queue] = make(map[ExchangeName]Handler)
	}
	e.handlersMap[queue][exchange] = handler
}

func (e *Engine) PrepareConsumer(ctx context.Context, queue QueueName, group ExchangeName) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "Engine@PrepareConsumer")
	if handler := e.FindHandler(queue, group); handler != nil {
		if consumer := e.FindConsumer(queue, group); consumer == nil {
			if _, ok := e.consumers[queue]; !ok {
				e.consumers[queue] = make(map[ExchangeName]Consumer)
			}
			if conn, err := connections.NewRabbitMQConnection(
				ctx,
				e.config.Rabbitmq,
			); err != nil {
				logger.Error("error during prepare consumer", "err", err)
				return
			} else {
				e.consumers[queue][group] = NewRabbitmqConsumer(
					conn,
					queue,
					group,
					handler,
				)
			}
		}
	}
}

func (e *Engine) Run(ctx context.Context) {
	logger := pkg.GetLoggerFromContext(ctx)
	logger.DebugContext(ctx, "running consumers...")
	for queue, groups := range e.consumers {
		for group, consumer := range groups {
			logger.Info("Start consume", "queue", queue, "group", group)
			go consumer.Consume(ctx)
			logger.Info("Consume started", "queue", queue, "group", group)
		}
	}
}

func (e *Engine) FindHandler(queue QueueName, group ExchangeName) Handler {
	if found, ok := e.handlersMap[queue]; ok {
		if handler, ok := found[group]; ok {
			return handler
		}
	}
	return nil
}

func (e *Engine) FindConsumer(queue QueueName, group ExchangeName) Consumer {
	if found, ok := e.consumers[queue]; ok {
		if consumer, ok := found[group]; ok {
			return consumer
		}
	}
	return nil
}
