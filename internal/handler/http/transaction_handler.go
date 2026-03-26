package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strconv"
	"time"

	"transaction-aggregator/internal/domain"
	"transaction-aggregator/internal/service"
)

type Handler struct {
	service *service.TransactionService
}

func NewTransactionHandler(service *service.TransactionService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(mux *nethttp.ServeMux) {
	mux.HandleFunc("POST /transactions", h.createTransaction)
	mux.HandleFunc("GET /transactions", h.listTransactions)
	mux.HandleFunc("GET /transactions/aggregate", h.aggregateTransactions)
	mux.HandleFunc("GET /health", h.health)
}

func (h *Handler) createTransaction(w nethttp.ResponseWriter, r *nethttp.Request) {
	var payload domain.Transaction
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	tx, err := h.service.Create(r.Context(), payload)
	if err != nil {
		status := nethttp.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidTransaction) {
			status = nethttp.StatusBadRequest
		}

		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, nethttp.StatusCreated, tx)
}

func (h *Handler) listTransactions(w nethttp.ResponseWriter, r *nethttp.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	result, err := h.service.List(r.Context(), filter)
	if err != nil {
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, nethttp.StatusOK, result)
}

func (h *Handler) aggregateTransactions(w nethttp.ResponseWriter, r *nethttp.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		writeJSON(w, nethttp.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	result, err := h.service.Aggregate(r.Context(), filter)
	if err != nil {
		writeJSON(w, nethttp.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, nethttp.StatusOK, result)
}

func (h *Handler) health(w nethttp.ResponseWriter, _ *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func parseFilter(r *nethttp.Request) (domain.TransactionFilter, error) {
	query := r.URL.Query()
	filter := domain.TransactionFilter{
		Category: query.Get("category"),
		Type:     domain.TransactionType(query.Get("type")),
	}

	accountID := query.Get("account_id")
	if accountID != "" {
		parsed, err := strconv.ParseInt(accountID, 10, 64)
		if err != nil {
			return domain.TransactionFilter{}, errors.New("invalid account_id parameter")
		}
		filter.AccountID = parsed
	}

	from, err := parseTime(query.Get("from"))
	if err != nil {
		return domain.TransactionFilter{}, errors.New("invalid from parameter")
	}
	to, err := parseTime(query.Get("to"))
	if err != nil {
		return domain.TransactionFilter{}, errors.New("invalid to parameter")
	}

	filter.From = from
	filter.To = to

	return filter, nil
}

func parseTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
