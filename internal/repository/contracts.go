package repository

import (
	"context"
	"time"

	"transaction-aggregator/internal/domain"
)

type TransactionRepository interface {
	CreateTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	GetTransactionsByUser(ctx context.Context, userID int64) ([]domain.Transaction, error)
	GetStatsByCategory(ctx context.Context, userID int64, from, to *time.Time) ([]domain.CategoryStats, error)
	GetMonthlyStats(ctx context.Context, userID int64, year int) ([]domain.MonthlyStats, error)

	Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error)
	Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error)
}
