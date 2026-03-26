package repository

import (
	"context"

	"transaction-aggregator/internal/domain"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error)
	Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error)
}
