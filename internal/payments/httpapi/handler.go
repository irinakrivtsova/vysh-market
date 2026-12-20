package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/irinakrivtsova/vysh-market/internal/payments/domain"
	"github.com/irinakrivtsova/vysh-market/internal/payments/service"
)

const maxRequestSize = 1024

type handler struct {
	payments *service.Service
}

func New(payments *service.Service) http.Handler {
	h := &handler{payments: payments}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.createAccount)
	mux.HandleFunc("GET /accounts/balance", h.getBalance)
	mux.HandleFunc("POST /accounts/deposit", h.deposit)
	return mux
}

func (h *handler) createAccount(w http.ResponseWriter, r *http.Request) {
	account, err := h.payments.CreateAccount(r.Context(), r.Header.Get("X-User-ID"))
	if err != nil {
		writeServiceError(w, err, "Cannot create account")
		return
	}
	writeJSON(w, http.StatusCreated, account)
}

func (h *handler) getBalance(w http.ResponseWriter, r *http.Request) {
	account, err := h.payments.GetAccount(r.Context(), r.Header.Get("X-User-ID"))
	if err != nil {
		writeServiceError(w, err, "Cannot get balance")
		return
	}
	writeJSON(w, http.StatusOK, account)
}

func (h *handler) deposit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Amount int64 `json:"amount"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Expected a JSON object with an integer amount in rubles")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Expected a single JSON object")
		return
	}

	account, err := h.payments.Deposit(r.Context(), r.Header.Get("X-User-ID"), input.Amount)
	if err != nil {
		writeServiceError(w, err, "Cannot deposit money")
		return
	}
	writeJSON(w, http.StatusOK, account)
}

func writeServiceError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrMissingUserID), errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, domain.ErrBalanceOverflow):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrAccountExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("%s: %v", fallback, err)
		writeError(w, http.StatusInternalServerError, fallback)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
