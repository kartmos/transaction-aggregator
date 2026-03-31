package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"transaction-aggregator/internal/domain"
	"transaction-aggregator/internal/repository"
)

var ErrInvalidTransaction = errors.New("invalid transaction")

type TransactionService struct {
	repo   repository.TransactionRepository
	logger *slog.Logger
}

func NewTransactionService(repo repository.TransactionRepository) *TransactionService {
	return &TransactionService{
		repo:   repo,
		logger: slog.Default().With("layer", "service", "component", "transaction_service"),
	}
}

func (s *TransactionService) AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if tx.AccountID <= 0 || strings.TrimSpace(tx.Currency) == "" || strings.TrimSpace(tx.Category) == "" {
		s.logger.Warn("transaction validation failed",
			"account_id", tx.AccountID,
			"category", tx.Category,
			"currency", tx.Currency,
		)
		return domain.Transaction{}, ErrInvalidTransaction
	}
	if tx.Amount == 0 {
		s.logger.Warn("transaction validation failed", "reason", "amount is zero", "account_id", tx.AccountID)
		return domain.Transaction{}, ErrInvalidTransaction
	}
	if tx.Type != domain.TransactionTypeIncome && tx.Type != domain.TransactionTypeExpense && tx.Type != domain.TransactionTypeTransfer {
		s.logger.Warn("transaction validation failed", "reason", "invalid type", "type", tx.Type)
		return domain.Transaction{}, ErrInvalidTransaction
	}
	if tx.Date.IsZero() {
		tx.Date = time.Now().UTC()
	}
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now().UTC()
	}
	if tx.UpdatedAt.IsZero() {
		tx.UpdatedAt = tx.CreatedAt
	}

	created, err := s.repo.CreateTransaction(ctx, tx)
	if err != nil {
		s.logger.Error("failed to add transaction",
			"account_id", tx.AccountID,
			"category", tx.Category,
			"type", tx.Type,
			"error", err,
		)
		return domain.Transaction{}, err
	}

	s.logger.Info("transaction added",
		"transaction_id", created.ID,
		"account_id", created.AccountID,
		"amount", created.Amount,
		"category", created.Category,
		"type", created.Type,
	)

	return created, nil
}

func (s *TransactionService) CalculateStats(
	ctx context.Context,
	userID int64,
	year int,
) ([]domain.MonthlyStats, error) {
	if userID <= 0 || year <= 0 {
		s.logger.Warn("monthly stats validation failed", "user_id", userID, "year", year)
		return nil, ErrInvalidTransaction
	}

	stats, err := s.repo.GetMonthlyStats(ctx, userID, year)
	if err != nil {
		s.logger.Error("failed to calculate monthly stats", "user_id", userID, "year", year, "error", err)
		return nil, err
	}

	s.logger.Info("monthly stats calculated", "user_id", userID, "year", year, "items", len(stats))

	return stats, nil
}

func (s *TransactionService) AggregateByCategory(
	ctx context.Context,
	userID int64,
	from, to *time.Time,
) ([]domain.CategoryStats, error) {
	if userID <= 0 {
		s.logger.Warn("category aggregation validation failed", "user_id", userID)
		return nil, ErrInvalidTransaction
	}

	stats, err := s.repo.GetStatsByCategory(ctx, userID, from, to)
	if err != nil {
		s.logger.Error("failed to aggregate category stats", "user_id", userID, "error", err)
		return nil, err
	}

	s.logger.Info("category stats aggregated", "user_id", userID, "items", len(stats))

	return stats, nil
}

func (s *TransactionService) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	return s.AddTransaction(ctx, tx)
}

func (s *TransactionService) GetTransactionsByUser(ctx context.Context, userID int64) ([]domain.Transaction, error) {
	if userID <= 0 {
		s.logger.Warn("get transactions validation failed", "user_id", userID)
		return nil, ErrInvalidTransaction
	}

	transactions, err := s.repo.GetTransactionsByUser(ctx, userID)
	if err != nil {
		s.logger.Error("failed to get transactions by user", "user_id", userID, "error", err)
		return nil, err
	}

	s.logger.Info("transactions loaded", "user_id", userID, "count", len(transactions))

	return transactions, nil
}

func (s *TransactionService) List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	return s.repo.List(ctx, filter)
}

func (s *TransactionService) Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error) {
	return s.repo.Aggregate(ctx, filter)
}
