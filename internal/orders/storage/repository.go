package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/irinakrivtsova/vysh-market/internal/orders/domain"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateOrder(ctx context.Context, userID string, amount int64, description string) (domain.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Order{}, fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		INSERT INTO orders (user_id, amount, description) VALUES ($1, $2, $3)
		RETURNING id, user_id, amount, description, status, created_at`, userID, amount, description)
	order, err := scanOrder(row)
	if err != nil {
		return domain.Order{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO outbox (order_id, user_id, amount) VALUES ($1, $2, $3)`,
		order.ID, order.UserID, order.Amount)
	if err != nil {
		return domain.Order{}, fmt.Errorf("save payment request: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return domain.Order{}, fmt.Errorf("commit order transaction: %w", err)
	}
	return order, nil
}

func (r *Repository) ListOrders(ctx context.Context, userID string) ([]domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, amount, description, status, created_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, nil
}

func (r *Repository) GetOrder(ctx context.Context, userID, orderID string) (domain.Order, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, amount, description, status, created_at
		FROM orders WHERE user_id = $1 AND id = $2`, userID, orderID)
	order, err := scanOrder(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	return order, err
}

func scanOrder(row interface{ Scan(...any) error }) (domain.Order, error) {
	var order domain.Order
	err := row.Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status, &order.CreatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("read order: %w", err)
	}
	return order, nil
}
