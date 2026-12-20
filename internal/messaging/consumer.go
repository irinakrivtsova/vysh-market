package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/irinakrivtsova/vysh-market/internal/events"
)

func RunConsumer[T events.Message](ctx context.Context, url, queue string, handle func(context.Context, T) error) {
	for ctx.Err() == nil {
		err := consume(ctx, url, queue, handle)
		if ctx.Err() != nil {
			return
		}
		log.Printf("consume %s: %v", queue, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func consume[T events.Message](ctx context.Context, url, queue string, handle func(context.Context, T) error) error {
	conn, channel, err := openChannel(url)
	if err != nil {
		return err
	}
	defer func() { conn.CloseDeadline(time.Now().Add(time.Second)) }()

	if err := channel.Qos(1, 0, false); err != nil {
		return fmt.Errorf("set prefetch: %w", err)
	}
	deliveries, err := channel.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}

	for delivery := range deliveries {
		var message T
		if err := json.Unmarshal(delivery.Body, &message); err != nil || !message.Valid() {
			log.Printf("reject invalid message in %s", queue)
			if err := delivery.Reject(false); err != nil {
				return err
			}
			continue
		}

		for {
			err := handle(ctx, message)
			if err == nil {
				break
			}
			log.Printf("process %s for %s: %v", queue, message.ID(), err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Second):
			}
			if channel.IsClosed() {
				return errors.New("RabbitMQ channel closed")
			}
		}
		if err := delivery.Ack(false); err != nil {
			return fmt.Errorf("acknowledge %s: %w", message.ID(), err)
		}
	}
	return errors.New("delivery channel closed")
}
