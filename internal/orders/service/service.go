package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/irinakrivtsova/vysh-market/internal/orders/domain"
)

var (
	ErrMissingUserID      = errors.New("user ID is required")
	ErrInvalidAmount      = errors.New("amount must be a positive integer")
	ErrInvalidDescription = errors.New("a non-empty description without null characters is required")
	ErrInvalidOrderID     = errors.New("invalid order ID")
)

var orderIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Repository interface {
	CreateOrder(ctx context.Context, userID string, amount int64, description string) (domain.Order, error)
	ListOrders(ctx context.Context, userID string) ([]domain.Order, error)
	GetOrder(ctx context.Context, userID, orderID string) (domain.Order, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateOrder(ctx context.Context, userID string, amount int64, description string) (domain.Order, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Order{}, ErrMissingUserID
	}
	if amount <= 0 {
		return domain.Order{}, ErrInvalidAmount
	}
	description = strings.TrimSpace(description)
	if description == "" || strings.ContainsRune(description, 0) {
		return domain.Order{}, ErrInvalidDescription
	}
	return s.repository.CreateOrder(ctx, userID, amount, description)
}

func (s *Service) ListOrders(ctx context.Context, userID string) ([]domain.Order, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, ErrMissingUserID
	}
	return s.repository.ListOrders(ctx, userID)
}

func (s *Service) GetOrder(ctx context.Context, userID, orderID string) (domain.Order, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Order{}, ErrMissingUserID
	}
	if !orderIDPattern.MatchString(orderID) {
		return domain.Order{}, ErrInvalidOrderID
	}
	return s.repository.GetOrder(ctx, userID, orderID)
}
