package messaging

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/irinakrivtsova/vysh-market/internal/events"
)

type Outbox interface {
	NextMessage(ctx context.Context) (events.Message, error)
	MarkPublished(ctx context.Context, orderID string) error
}

type Sender interface {
	Connect() error
	Publish(ctx context.Context, message events.Message) error
	Close()
}

func RunOutbox(ctx context.Context, outbox Outbox, publisher Sender) {
	defer publisher.Close()

	for ctx.Err() == nil {
		sent, err := publishNext(ctx, outbox, publisher)
		if sent {
			continue
		}

		delay := time.Second
		if err != nil {
			log.Printf("publish from outbox: %v", err)
			delay = 5 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func publishNext(ctx context.Context, outbox Outbox, publisher Sender) (bool, error) {
	if err := publisher.Connect(); err != nil {
		return false, err
	}
	message, err := outbox.NextMessage(ctx)
	if err != nil || message == nil {
		return false, err
	}
	if err := publisher.Publish(ctx, message); err != nil {
		publisher.Close()
		return false, fmt.Errorf("publish message %s: %w", message.ID(), err)
	}
	if err := outbox.MarkPublished(ctx, message.ID()); err != nil {
		return false, err
	}
	return true, nil
}
