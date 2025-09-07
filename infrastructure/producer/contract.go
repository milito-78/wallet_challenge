package producer

import (
	"context"
	"time"
)

type Producer interface {
	Produce(ctx context.Context, exchange, queue string, data []byte) error
	DelayedProduce(ctx context.Context, exchange, queue string, data []byte, delay time.Duration) error
}
