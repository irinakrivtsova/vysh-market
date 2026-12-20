package domain

import (
	"errors"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

type Status string

const (
	New       Status = "NEW"
	Finished  Status = "FINISHED"
	Cancelled Status = "CANCELLED"
)

type Order struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Amount      int64     `json:"amount"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
