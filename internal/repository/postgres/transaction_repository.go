package postgres

import (
	"context"
	"time"

	"transaction-aggregator/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) CreateTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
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

func (r *TransactionRepository) GetTransactionsByUser(ctx context.Context, userID int64) ([]domain.Transaction, error) {
	query := `
		SELECT
			t.id,
			t.account_id,
			t.amount,
			t.category,
			t.type,
			t.transaction_date,
			t.currency,
			t.description,
			t.external_ref,
			t.created_at,
			t.updated_at
		FROM transactions t
		INNER JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1
		ORDER BY t.transaction_date DESC, t.id DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTransactions(rows)
}

func (r *TransactionRepository) GetStatsByCategory(
	ctx context.Context,
	userID int64,
	from, to *time.Time,
) ([]domain.CategoryStats, error) {
	query := `
		SELECT
			t.category,
			COUNT(*) AS transactions_count,
			COALESCE(SUM(t.amount), 0) AS total_amount,
			COALESCE(MAX(t.currency), '') AS currency
		FROM transactions t
		INNER JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1
		  AND ($2::timestamptz IS NULL OR t.transaction_date >= $2)
		  AND ($3::timestamptz IS NULL OR t.transaction_date <= $3)
		GROUP BY t.category
		ORDER BY total_amount DESC, t.category ASC
	`

	rows, err := r.pool.Query(ctx, query, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []domain.CategoryStats
	for rows.Next() {
		var item domain.CategoryStats
		if err := rows.Scan(&item.Category, &item.TransactionsCount, &item.TotalAmount, &item.Currency); err != nil {
			return nil, err
		}
		stats = append(stats, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}

func (r *TransactionRepository) GetMonthlyStats(
	ctx context.Context,
	userID int64,
	year int,
) ([]domain.MonthlyStats, error) {
	query := `
		SELECT
			TO_CHAR(DATE_TRUNC('month', t.transaction_date), 'YYYY-MM') AS month,
			COUNT(*) AS transactions_count,
			COALESCE(SUM(CASE WHEN t.type = 'income' THEN t.amount ELSE 0 END), 0) AS income_amount,
			COALESCE(SUM(CASE WHEN t.type = 'expense' THEN t.amount ELSE 0 END), 0) AS expense_amount,
			COALESCE(SUM(CASE
				WHEN t.type = 'income' THEN t.amount
				WHEN t.type = 'expense' THEN -t.amount
				ELSE 0
			END), 0) AS net_amount,
			COALESCE(MAX(t.currency), '') AS currency
		FROM transactions t
		INNER JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1
		  AND EXTRACT(YEAR FROM t.transaction_date) = $2
		GROUP BY DATE_TRUNC('month', t.transaction_date)
		ORDER BY DATE_TRUNC('month', t.transaction_date) ASC
	`

	rows, err := r.pool.Query(ctx, query, userID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []domain.MonthlyStats
	for rows.Next() {
		var item domain.MonthlyStats
		if err := rows.Scan(
			&item.Month,
			&item.TransactionsCount,
			&item.IncomeAmount,
			&item.ExpenseAmount,
			&item.NetAmount,
			&item.Currency,
		); err != nil {
			return nil, err
		}
		stats = append(stats, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}

func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	return r.CreateTransaction(ctx, tx)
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

	return scanTransactions(rows)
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

type transactionRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanTransactions(rows transactionRows) ([]domain.Transaction, error) {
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
