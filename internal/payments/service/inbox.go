package service

import (
	"context"
	"log"
	"time"
)

type Inbox interface {
	ProcessNextPayment(ctx context.Context) (bool, error)
}

func RunInbox(ctx context.Context, inbox Inbox) {
	for ctx.Err() == nil {
		processed, err := inbox.ProcessNextPayment(ctx)
		if processed {
			continue
		}

		delay := time.Second
		if err != nil {
			log.Printf("process payment: %v", err)
			delay = 5 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
