package consumer

import "context"

type QueueName string

type ExchangeName string

type Handler func(ctx context.Context, message []byte) (ack bool, err error)

type Consumer interface {
	Consume(ctx context.Context) error
	Ack(ctx context.Context, message any) error
	Close(ctx context.Context) error
}
