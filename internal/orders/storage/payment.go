package storage

import (
	"context"
	"fmt"

	"github.com/irinakrivtsova/vysh-market/internal/events"
	"github.com/irinakrivtsova/vysh-market/internal/orders/domain"
)

func (r *Repository) ApplyPaymentResult(ctx context.Context, result events.PaymentResult) error {
	status := domain.Cancelled
	if result.Outcome == events.Success {
		status = domain.Finished
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE orders SET status = $2 WHERE id = $1 AND status = 'NEW'`, result.OrderID, status)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	return nil
}
