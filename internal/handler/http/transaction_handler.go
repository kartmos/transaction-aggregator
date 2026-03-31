package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"transaction-aggregator/internal/domain"
	"transaction-aggregator/internal/service"
)

type Handler struct {
	service *service.TransactionService
}

type createTransactionRequest struct {
	AccountID   int64  `json:"account_id"`
	Amount      int64  `json:"amount"`
	Category    string `json:"category"`
	Type        string `json:"type"`
	Date        string `json:"date"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
	ExternalRef string `json:"external_ref"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type transactionsResponse struct {
	Transactions []domain.Transaction `json:"transactions"`
}

type categoryStatsResponse struct {
	Items []domain.CategoryStats `json:"items"`
}

type monthlyStatsResponse struct {
	Items []domain.MonthlyStats `json:"items"`
}

func NewTransactionHandler(service *service.TransactionService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(mux *nethttp.ServeMux) {
	mux.HandleFunc("POST /transactions", h.createTransaction)
	mux.HandleFunc("GET /transactions", h.getTransactions)
	mux.HandleFunc("GET /stats/categories", h.getCategoryStats)
	mux.HandleFunc("GET /stats/monthly", h.getMonthlyStats)
	mux.HandleFunc("GET /health", h.health)
}

func (h *Handler) createTransaction(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req createTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	tx, err := buildTransactionFromRequest(req)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	created, err := h.service.AddTransaction(r.Context(), tx)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusCreated, created)
}

func (h *Handler) getTransactions(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, err := parseRequiredInt64(r, "user_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	transactions, err := h.service.GetTransactionsByUser(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusOK, transactionsResponse{Transactions: transactions})
}

func (h *Handler) getCategoryStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, err := parseRequiredInt64(r, "user_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	from, err := parseOptionalTime(r.URL.Query().Get("from"))
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid from parameter")
		return
	}

	to, err := parseOptionalTime(r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid to parameter")
		return
	}

	items, err := h.service.AggregateByCategory(r.Context(), userID, from, to)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusOK, categoryStatsResponse{Items: items})
}

func (h *Handler) getMonthlyStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, err := parseRequiredInt64(r, "user_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	year, err := parseRequiredInt(r, "year")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	items, err := h.service.CalculateStats(r.Context(), userID, year)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusOK, monthlyStatsResponse{Items: items})
}

func (h *Handler) health(w nethttp.ResponseWriter, _ *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func buildTransactionFromRequest(req createTransactionRequest) (domain.Transaction, error) {
	if req.AccountID <= 0 {
		return domain.Transaction{}, errors.New("account_id is required")
	}
	if req.Amount == 0 {
		return domain.Transaction{}, errors.New("amount must not be zero")
	}
	if strings.TrimSpace(req.Category) == "" {
		return domain.Transaction{}, errors.New("category is required")
	}
	if strings.TrimSpace(req.Type) == "" {
		return domain.Transaction{}, errors.New("type is required")
	}
	if strings.TrimSpace(req.Currency) == "" {
		return domain.Transaction{}, errors.New("currency is required")
	}

	transactionDate, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		return domain.Transaction{}, errors.New("date must be in RFC3339 format")
	}

	return domain.Transaction{
		AccountID:   req.AccountID,
		Amount:      req.Amount,
		Category:    req.Category,
		Type:        domain.TransactionType(req.Type),
		Date:        transactionDate,
		Currency:    strings.ToUpper(req.Currency),
		Description: req.Description,
		ExternalRef: req.ExternalRef,
	}, nil
}

func parseRequiredInt64(r *nethttp.Request, key string) (int64, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return 0, errors.New(key + " is required")
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New("invalid " + key)
	}

	return parsed, nil
}

func parseRequiredInt(r *nethttp.Request, key string) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return 0, errors.New(key + " is required")
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New("invalid " + key)
	}

	return parsed, nil
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func handleServiceError(w nethttp.ResponseWriter, err error) {
	if errors.Is(err, service.ErrInvalidTransaction) {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	writeError(w, nethttp.StatusInternalServerError, "internal server error")
}

func writeError(w nethttp.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
