package events

import (
	"regexp"
	"strings"
)

const (
	RequestQueue = "payment.requested"
	ResultQueue  = "payment.result"
	Success      = "success"
	Failure      = "fail"
)

type PaymentRequest struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type PaymentResult struct {
	OrderID string `json:"order_id"`
	Outcome string `json:"outcome"`
}

type Message interface {
	ID() string
	Valid() bool
}

var orderIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (r PaymentRequest) ID() string { return r.OrderID }
func (r PaymentResult) ID() string  { return r.OrderID }

func (r PaymentRequest) Valid() bool {
	return orderIDPattern.MatchString(r.OrderID) && strings.TrimSpace(r.UserID) != "" &&
		!strings.ContainsRune(r.UserID, 0) && r.Amount > 0
}

func (r PaymentResult) Valid() bool {
	return orderIDPattern.MatchString(r.OrderID) && (r.Outcome == Success || r.Outcome == Failure)
}
