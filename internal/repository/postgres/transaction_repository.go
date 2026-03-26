package postgres

import (
	"context"

	"transaction-aggregator/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	query := `
		INSERT INTO transactions (
			account_id, amount, category, type, transaction_date, currency, description, external_ref, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING
			id, account_id, amount, category, type, transaction_date, currency, description, external_ref, created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		tx.AccountID,
		tx.Amount,
		tx.Category,
		tx.Type,
		tx.Date,
		tx.Currency,
		tx.Description,
		tx.ExternalRef,
		tx.CreatedAt,
		tx.UpdatedAt,
	).Scan(
		&tx.ID,
		&tx.AccountID,
		&tx.Amount,
		&tx.Category,
		&tx.Type,
		&tx.Date,
		&tx.Currency,
		&tx.Description,
		&tx.ExternalRef,
		&tx.CreatedAt,
		&tx.UpdatedAt,
	)
	if err != nil {
		return domain.Transaction{}, err
	}

	return tx, nil
}

func (r *TransactionRepository) List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	query := `
		SELECT
			id, account_id, amount, category, type, transaction_date, currency, description, external_ref, created_at, updated_at
		FROM transactions
		WHERE ($1 = 0 OR account_id = $1)
		  AND ($2 = '' OR category = $2)
		  AND ($3 = '' OR type = $3)
		  AND ($4::timestamptz IS NULL OR transaction_date >= $4)
		  AND ($5::timestamptz IS NULL OR transaction_date <= $5)
		ORDER BY transaction_date DESC, id DESC
	`

	rows, err := r.pool.Query(ctx, query, filter.AccountID, filter.Category, filter.Type, filter.From, filter.To)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		if err := rows.Scan(
			&tx.ID,
			&tx.AccountID,
			&tx.Amount,
			&tx.Category,
			&tx.Type,
			&tx.Date,
			&tx.Currency,
			&tx.Description,
			&tx.ExternalRef,
			&tx.CreatedAt,
			&tx.UpdatedAt,
		); err != nil {
			return nil, err
		}

		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *TransactionRepository) Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error) {
	query := `
		SELECT
			COUNT(*) AS count,
			COALESCE(SUM(amount), 0) AS total_amount,
			COALESCE(MAX(currency), '') AS currency
		FROM transactions
		WHERE ($1 = 0 OR account_id = $1)
		  AND ($2 = '' OR category = $2)
		  AND ($3 = '' OR type = $3)
		  AND ($4::timestamptz IS NULL OR transaction_date >= $4)
		  AND ($5::timestamptz IS NULL OR transaction_date <= $5)
	`

	stats := domain.TransactionStats{
		AccountID: filter.AccountID,
		Category:  filter.Category,
		Type:      string(filter.Type),
	}

	if filter.From != nil {
		stats.PeriodStart = filter.From.Format(timeLayout)
	}
	if filter.To != nil {
		stats.PeriodEnd = filter.To.Format(timeLayout)
	}

	err := r.pool.QueryRow(ctx, query, filter.AccountID, filter.Category, filter.Type, filter.From, filter.To).
		Scan(&stats.Count, &stats.TotalAmount, &stats.Currency)
	if err != nil {
		return domain.TransactionStats{}, err
	}

	return stats, nil
}

const timeLayout = "2006-01-02T15:04:05Z07:00"
