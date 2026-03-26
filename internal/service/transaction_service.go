package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"transaction-aggregator/internal/domain"
	"transaction-aggregator/internal/repository"
)

var ErrInvalidTransaction = errors.New("invalid transaction")

type TransactionService struct {
	repo repository.TransactionRepository
}

func NewTransactionService(repo repository.TransactionRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if tx.AccountID <= 0 || strings.TrimSpace(tx.Currency) == "" || strings.TrimSpace(tx.Category) == "" {
		return domain.Transaction{}, ErrInvalidTransaction
	}
	if tx.Amount == 0 {
		return domain.Transaction{}, ErrInvalidTransaction
	}
	if tx.Type != domain.TransactionTypeIncome && tx.Type != domain.TransactionTypeExpense && tx.Type != domain.TransactionTypeTransfer {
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

	return s.repo.Create(ctx, tx)
}

func (s *TransactionService) List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	return s.repo.List(ctx, filter)
}

func (s *TransactionService) Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error) {
	return s.repo.Aggregate(ctx, filter)
}
