package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/irinakrivtsova/vysh-market/internal/events"
)

func (r *Repository) SavePaymentRequest(ctx context.Context, request events.PaymentRequest) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO inbox (order_id, user_id, amount) VALUES ($1, $2, $3)
		ON CONFLICT (order_id) DO NOTHING`, request.OrderID, request.UserID, request.Amount)
	if err != nil {
		return fmt.Errorf("save payment request: %w", err)
	}
	return nil
}

func (r *Repository) ProcessNextPayment(ctx context.Context) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin payment transaction: %w", err)
	}
	defer tx.Rollback()

	var request events.PaymentRequest
	err = tx.QueryRowContext(ctx, `
		SELECT order_id, user_id, amount FROM inbox
		WHERE processed_at IS NULL
		ORDER BY received_at, order_id
		LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&request.OrderID, &request.UserID, &request.Amount)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read payment request: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE accounts SET balance = balance - $2
		WHERE user_id = $1 AND balance >= $2`, request.UserID, request.Amount)
	if err != nil {
		return false, fmt.Errorf("debit account: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check debit: %w", err)
	}
	outcome := events.Failure
	if count == 1 {
		outcome = events.Success
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO outbox (order_id, outcome) VALUES ($1, $2)`, request.OrderID, outcome)
	if err != nil {
		return false, fmt.Errorf("save payment result: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE inbox SET processed_at = NOW() WHERE order_id = $1`, request.OrderID)
	if err != nil {
		return false, fmt.Errorf("mark payment as processed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit payment transaction: %w", err)
	}
	return true, nil
}
