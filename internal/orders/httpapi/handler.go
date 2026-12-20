package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/irinakrivtsova/vysh-market/internal/orders/domain"
	"github.com/irinakrivtsova/vysh-market/internal/orders/service"
)

const maxRequestSize = 16 * 1024

type handler struct {
	orders *service.Service
}

func New(orders *service.Service) http.Handler {
	h := &handler{orders: orders}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.createOrder)
	mux.HandleFunc("GET /orders", h.listOrders)
	mux.HandleFunc("GET /orders/{id}", h.getOrder)
	return mux
}

func (h *handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Expected a JSON object with an integer amount in rubles and a description")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Expected a single JSON object")
		return
	}

	order, err := h.orders.CreateOrder(r.Context(), r.Header.Get("X-User-ID"), input.Amount, input.Description)
	if err != nil {
		writeServiceError(w, err, "Cannot create order")
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (h *handler) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orders.ListOrders(r.Context(), r.Header.Get("X-User-ID"))
	if err != nil {
		writeServiceError(w, err, "Cannot list orders")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *handler) getOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.GetOrder(r.Context(), r.Header.Get("X-User-ID"), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err, "Cannot get order")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func writeServiceError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrMissingUserID), errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, service.ErrInvalidDescription), errors.Is(err, service.ErrInvalidOrderID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrOrderNotFound):
		writeError(w, http.StatusNotFound, err.Error())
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
