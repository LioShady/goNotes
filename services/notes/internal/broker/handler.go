package broker

import (
	"context"
	"encoding/json"
	"goNotes/services/notes/internal/domain"

	"github.com/rabbitmq/amqp091-go"
)

// handleDelivery обрабатывает одно сообщение из очереди.
// Успех -> Ack, ошибка -> Nack(requeue=false) -> DLX -> DLQ.
func (c *Consumer) handleDelivery(ctx context.Context, d amqp091.Delivery) {
	var event domain.UserRegisteredEvent
	if err := json.Unmarshal(d.Body, &event); err != nil {
		c.logger.Printf("unmarshal user.registered: %v", err)
		_ = d.Nack(false, false)
		return
	}

	if event.UserID <= 0 {
		c.logger.Printf("invalid user.registered: user_id=%d", event.UserID)
		_ = d.Nack(false, false)
		return
	}

	note, err := c.service.HandleUserRegistered(ctx, event)
	if err != nil {
		c.logger.Printf("handle user.registered user_id=%d: %v", event.UserID, err)
		_ = d.Nack(false, false)
		return
	}

	if note == nil {
		c.logger.Printf("user.registered already processed user_id=%d", event.UserID)
	} else {
		c.logger.Printf("welcome note created id=%d user_id=%d", note.ID, event.UserID)
	}

	if err := d.Ack(false); err != nil {
		c.logger.Printf("ack user.registered: %v", err)
	}
}
