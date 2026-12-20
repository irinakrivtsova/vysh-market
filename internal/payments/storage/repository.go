package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/irinakrivtsova/vysh-market/internal/payments/domain"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateAccount(ctx context.Context, userID string) (domain.Account, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO accounts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
		RETURNING user_id, balance, created_at`, userID)
	return scanAccount(row, domain.ErrAccountExists)
}

func (r *Repository) GetAccount(ctx context.Context, userID string) (domain.Account, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT user_id, balance, created_at FROM accounts WHERE user_id = $1`, userID)
	return scanAccount(row, domain.ErrAccountNotFound)
}

func (r *Repository) Deposit(ctx context.Context, userID string, amount int64) (domain.Account, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE accounts SET balance = balance + $2
		WHERE user_id = $1
		RETURNING user_id, balance, created_at`, userID, amount)
	return scanAccount(row, domain.ErrAccountNotFound)
}

func scanAccount(row *sql.Row, noRows error) (domain.Account, error) {
	var account domain.Account
	err := row.Scan(&account.UserID, &account.Balance, &account.CreatedAt)
	var pgErr interface{ SQLState() string }
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return domain.Account{}, noRows
	case errors.As(err, &pgErr) && pgErr.SQLState() == "22003":
		return domain.Account{}, domain.ErrBalanceOverflow
	case err != nil:
		return domain.Account{}, fmt.Errorf("read account: %w", err)
	}
	return account, nil
}
