package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/irinakrivtsova/vysh-market/internal/events"
)

func (r *Repository) NextMessage(ctx context.Context) (events.Message, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT order_id, outcome FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, order_id
		LIMIT 1`)

	var result events.PaymentResult
	err := row.Scan(&result.OrderID, &result.Outcome)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read payment result: %w", err)
	}
	return result, nil
}

func (r *Repository) MarkPublished(ctx context.Context, orderID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox SET published_at = NOW()
		WHERE order_id = $1 AND published_at IS NULL`, orderID)
	if err != nil {
		return fmt.Errorf("mark payment result %s as published: %w", orderID, err)
	}
	return nil
}
