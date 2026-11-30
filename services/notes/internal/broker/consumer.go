package broker

import (
	"context"
	"fmt"
	"goNotes/services/notes/internal/notes"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	queue   string
	service *notes.Service
	logger  *log.Logger
}

func New(
	url string,
	exchange string,
	queue string,
	dlx string,
	dlq string,
	prefetch int,
	service *notes.Service,
	logger *log.Logger,
) (*Consumer, error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open channel: %w", err)
	}

	if err := declareTopology(ch, exchange, queue, dlx, dlq); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	if err := ch.Qos(prefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("set qos: %w", err)
	}

	logger.Printf("rabbitmq consumer initialized: queue=%s exchange=%s", queue, exchange)

	return &Consumer{
		conn:    conn,
		channel: ch,
		queue:   queue,
		service: service,
		logger:  logger,
	}, nil
}

// Run запускает цикл Consume и блокируется до отмены ctx.
func (c *Consumer) Run(ctx context.Context) error {
	deliveries, err := c.channel.Consume(
		c.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume %s: %w", c.queue, err)
	}

	c.logger.Printf("rabbitmq consumer started on queue %s", c.queue)

	for {
		select {
		case <-ctx.Done():
			c.logger.Println("rabbitmq consumer stopping...")
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("deliveries channel closed")
			}
			c.handleDelivery(ctx, delivery)
		}
	}
}

func (c *Consumer) Close() {
	if c.channel != nil {
		if err := c.channel.Close(); err != nil {
			c.logger.Printf("rabbitmq channel close: %v", err)
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			c.logger.Printf("rabbitmq conn close: %v", err)
		}
	}
	c.logger.Println("rabbitmq consumer closed")
}
