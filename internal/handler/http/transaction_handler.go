package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"transaction-aggregator/internal/auth"
	"transaction-aggregator/internal/domain"
	"transaction-aggregator/internal/service"
)

type Handler struct {
	service *service.TransactionService
	auth    *auth.Manager
	logger  *slog.Logger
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

type loginRequest struct {
	UserID int64 `json:"user_id"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func NewTransactionHandler(service *service.TransactionService, authManager *auth.Manager) *Handler {
	return &Handler{
		service: service,
		auth:    authManager,
		logger:  slog.Default().With("layer", "handler", "component", "http"),
	}
}

func (h *Handler) Register(mux *nethttp.ServeMux) {
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /auth/login", h.login)
	mux.Handle("POST /transactions", h.AuthMiddleware(nethttp.HandlerFunc(h.createTransaction)))
	mux.Handle("GET /transactions", h.AuthMiddleware(nethttp.HandlerFunc(h.getTransactions)))
	mux.Handle("GET /stats/categories", h.AuthMiddleware(nethttp.HandlerFunc(h.getCategoryStats)))
	mux.Handle("GET /stats/monthly", h.AuthMiddleware(nethttp.HandlerFunc(h.getMonthlyStats)))
}

func (h *Handler) login(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("invalid login request body", "path", r.URL.Path, "error", err)
		writeError(w, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	if req.UserID <= 0 {
		writeError(w, nethttp.StatusBadRequest, "user_id is required")
		return
	}

	token, err := h.auth.GenerateToken(req.UserID)
	if err != nil {
		h.logger.Error("failed to generate token", "user_id", req.UserID, "error", err)
		writeError(w, nethttp.StatusInternalServerError, "internal server error")
		return
	}

	h.logger.Info("user logged in", "user_id", req.UserID)
	writeJSON(w, nethttp.StatusOK, loginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
	})
}

func (h *Handler) createTransaction(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req createTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("invalid request body", "path", r.URL.Path, "error", err)
		writeError(w, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	tx, err := buildTransactionFromRequest(req)
	if err != nil {
		h.logger.Warn("transaction request validation failed", "path", r.URL.Path, "error", err)
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	created, err := h.service.AddTransaction(r.Context(), tx)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	writeJSON(w, nethttp.StatusCreated, created)
}

func (h *Handler) getTransactions(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.logger.Error("user id missing in context", "path", r.URL.Path)
		writeError(w, nethttp.StatusUnauthorized, "unauthorized")
		return
	}

	transactions, err := h.service.GetTransactionsByUser(r.Context(), userID)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	writeJSON(w, nethttp.StatusOK, transactionsResponse{Transactions: transactions})
}

func (h *Handler) getCategoryStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.logger.Error("user id missing in context", "path", r.URL.Path)
		writeError(w, nethttp.StatusUnauthorized, "unauthorized")
		return
	}

	from, err := parseOptionalTime(r.URL.Query().Get("from"))
	if err != nil {
		h.logger.Warn("invalid query parameter", "path", r.URL.Path, "parameter", "from", "error", err)
		writeError(w, nethttp.StatusBadRequest, "invalid from parameter")
		return
	}

	to, err := parseOptionalTime(r.URL.Query().Get("to"))
	if err != nil {
		h.logger.Warn("invalid query parameter", "path", r.URL.Path, "parameter", "to", "error", err)
		writeError(w, nethttp.StatusBadRequest, "invalid to parameter")
		return
	}

	items, err := h.service.AggregateByCategory(r.Context(), userID, from, to)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	writeJSON(w, nethttp.StatusOK, categoryStatsResponse{Items: items})
}

func (h *Handler) getMonthlyStats(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.logger.Error("user id missing in context", "path", r.URL.Path)
		writeError(w, nethttp.StatusUnauthorized, "unauthorized")
		return
	}

	year, err := parseRequiredInt(r, "year")
	if err != nil {
		h.logger.Warn("invalid query parameter", "path", r.URL.Path, "parameter", "year", "error", err)
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	items, err := h.service.CalculateStats(r.Context(), userID, year)
	if err != nil {
		h.handleServiceError(w, r, err)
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

func (h *Handler) handleServiceError(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
	if errors.Is(err, service.ErrInvalidTransaction) {
		h.logger.Warn("request failed", "path", r.URL.Path, "error", err)
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	h.logger.Error("request failed", "path", r.URL.Path, "error", err)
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

func LoggingMiddleware(logger *slog.Logger) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			startedAt := time.Now()
			recorder := &responseRecorder{
				ResponseWriter: w,
				statusCode:     nethttp.StatusOK,
			}

			next.ServeHTTP(recorder, r)

			logger.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"query", r.URL.RawQuery,
				"status", recorder.statusCode,
				"duration_ms", time.Since(startedAt).Milliseconds(),
				"remote_addr", r.RemoteAddr,
			)
		})
	}
}

func (h *Handler) AuthMiddleware(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			writeError(w, nethttp.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
			writeError(w, nethttp.StatusUnauthorized, "invalid authorization header")
			return
		}

		userID, err := h.auth.ParseToken(parts[1])
		if err != nil {
			h.logger.Warn("invalid jwt token", "path", r.URL.Path, "error", err)
			writeError(w, nethttp.StatusUnauthorized, "invalid token")
			return
		}

		next.ServeHTTP(w, r.WithContext(auth.WithUserID(r.Context(), userID)))
	})
}

type responseRecorder struct {
	nethttp.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}
