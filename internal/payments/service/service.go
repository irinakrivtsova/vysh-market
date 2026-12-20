package service

import (
	"context"
	"errors"
	"strings"

	"github.com/irinakrivtsova/vysh-market/internal/payments/domain"
)

var (
	ErrMissingUserID = errors.New("user ID is required")
	ErrInvalidAmount = errors.New("amount must be a positive integer")
)

type Repository interface {
	CreateAccount(ctx context.Context, userID string) (domain.Account, error)
	GetAccount(ctx context.Context, userID string) (domain.Account, error)
	Deposit(ctx context.Context, userID string, amount int64) (domain.Account, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateAccount(ctx context.Context, userID string) (domain.Account, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Account{}, ErrMissingUserID
	}
	return s.repository.CreateAccount(ctx, userID)
}

func (s *Service) GetAccount(ctx context.Context, userID string) (domain.Account, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Account{}, ErrMissingUserID
	}
	return s.repository.GetAccount(ctx, userID)
}

func (s *Service) Deposit(ctx context.Context, userID string, amount int64) (domain.Account, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Account{}, ErrMissingUserID
	}
	if amount <= 0 {
		return domain.Account{}, ErrInvalidAmount
	}
	return s.repository.Deposit(ctx, userID, amount)
}
