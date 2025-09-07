package producer

import (
	"context"
	"sync"
	"time"

	"github.com/wagslane/go-rabbitmq"
)

type ProducersList struct {
	locker sync.RWMutex
	list   map[string]*rabbitmq.Publisher
}

func (p *ProducersList) Get(key string) *rabbitmq.Publisher {
	p.locker.RLock()
	defer p.locker.RUnlock()

	if find, ok := p.list[key]; ok {
		return find
	}
	return nil
}

func (p *ProducersList) Set(key string, value *rabbitmq.Publisher) {
	p.locker.Lock()
	defer p.locker.Unlock()
	p.list[key] = value
}

type RabbitmqProducer struct {
	conn      *rabbitmq.Conn
	producers *ProducersList
}

func NewRabbitmqProducer(conn *rabbitmq.Conn) *RabbitmqProducer {
	return &RabbitmqProducer{conn: conn, producers: &ProducersList{
		locker: sync.RWMutex{},
		list:   make(map[string]*rabbitmq.Publisher),
	}}
}

func (r *RabbitmqProducer) Produce(ctx context.Context, exchange, queue string, data []byte) error {
	if find := r.producers.Get(exchange + "-" + queue); find != nil {
		return find.PublishWithContext(
			ctx,
			data,
			[]string{queue},
			rabbitmq.WithPublishOptionsContentType("application/json"),
			rabbitmq.WithPublishOptionsExchange(exchange),
		)
	}

	producer, err := rabbitmq.NewPublisher(
		r.conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsExchangeName(exchange),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
		rabbitmq.WithPublisherOptionsExchangeKind("x-delayed-message"),
		rabbitmq.WithPublisherOptionsExchangeArgs(
			rabbitmq.Table{
				"x-delayed-type": "direct",
			},
		),
	)
	if err != nil {
		return err
	}
	r.producers.Set(exchange+"-"+queue, producer)
	return producer.PublishWithContext(
		ctx,
		data,
		[]string{queue},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsExchange(exchange),
	)
}

func (r *RabbitmqProducer) DelayedProduce(ctx context.Context, exchange, queue string, data []byte, delay time.Duration) error {
	headers := map[string]interface{}{"x-delay": delay.Milliseconds()}
	if find := r.producers.Get(exchange + "-" + queue); find != nil {
		return find.PublishWithContext(
			ctx,
			data,
			[]string{queue},
			rabbitmq.WithPublishOptionsExchange(exchange),
			rabbitmq.WithPublishOptionsHeaders(headers),
		)
	}

	producer, err := rabbitmq.NewPublisher(
		r.conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsExchangeName(exchange),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
		rabbitmq.WithPublisherOptionsExchangeKind("x-delayed-message"),
		rabbitmq.WithPublisherOptionsExchangeArgs(
			rabbitmq.Table{
				"x-delayed-type": "direct",
			},
		),
	)
	if err != nil {
		return err
	}
	r.producers.Set(exchange+"-"+queue, producer)
	return producer.PublishWithContext(
		ctx,
		data,
		[]string{queue},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsExchange(exchange),
		rabbitmq.WithPublishOptionsHeaders(headers),
	)
}
