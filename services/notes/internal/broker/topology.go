package broker

import (
	"fmt"

	"github.com/rabbitmq/amqp091-go"
)

func declareTopology(
	ch *amqp091.Channel,
	exchange string,
	queue string,
	dlx string,
	dlq string,
) error {
	// 1. Основной exchange (от auth-svc)
	if err := ch.ExchangeDeclare(
		exchange, "topic", true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare exchange %s: %w", exchange, err)
	}

	// 2. Dead-letter exchange
	if err := ch.ExchangeDeclare(
		dlx, "fanout", true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare dlx %s: %w", dlx, err)
	}

	// 3. Dead-letter queue
	if _, err := ch.QueueDeclare(
		dlq, true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare dlq %s: %w", dlq, err)
	}

	// Привязываем DLQ к DLX
	if err := ch.QueueBind(
		dlq, "", dlx, false, nil,
	); err != nil {
		return fmt.Errorf("bind dlq %s to dlx %s: %w", dlq, dlx, err)
	}

	// 4. Основная очередь с привязкой к DLX
	if _, err := ch.QueueDeclare(
		queue, true, false, false, false,
		amqp091.Table{
			"x-dead-letter-exchange": dlx,
		},
	); err != nil {
		return fmt.Errorf("declare queue %s: %w", queue, err)
	}

	// 5. Привязка очереди к exchange
	if err := ch.QueueBind(
		queue, "user.registered", exchange, false, nil,
	); err != nil {
		return fmt.Errorf("bind queue %s to exchange %s: %w", queue, exchange, err)
	}

	return nil
}
