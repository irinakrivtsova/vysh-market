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
		SELECT order_id, user_id, amount FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, order_id
		LIMIT 1`)

	var request events.PaymentRequest
	err := row.Scan(&request.OrderID, &request.UserID, &request.Amount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read payment request: %w", err)
	}
	return request, nil
}

func (r *Repository) MarkPublished(ctx context.Context, orderID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox SET published_at = NOW()
		WHERE order_id = $1 AND published_at IS NULL`, orderID)
	if err != nil {
		return fmt.Errorf("mark payment request %s as published: %w", orderID, err)
	}
	return nil
}
