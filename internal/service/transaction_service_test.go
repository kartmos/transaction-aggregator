package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"transaction-aggregator/internal/domain"
)

type transactionRepositoryMock struct {
	createTransactionFn   func(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	getMonthlyStatsFn     func(ctx context.Context, userID int64, year int) ([]domain.MonthlyStats, error)
	getTransactionsByUser func(ctx context.Context, userID int64) ([]domain.Transaction, error)
	getStatsByCategoryFn  func(ctx context.Context, userID int64, from, to *time.Time) ([]domain.CategoryStats, error)
}

func (m *transactionRepositoryMock) CreateTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if m.createTransactionFn == nil {
		return domain.Transaction{}, nil
	}

	return m.createTransactionFn(ctx, tx)
}

func (m *transactionRepositoryMock) GetTransactionsByUser(ctx context.Context, userID int64) ([]domain.Transaction, error) {
	if m.getTransactionsByUser == nil {
		return nil, nil
	}

	return m.getTransactionsByUser(ctx, userID)
}

func (m *transactionRepositoryMock) GetStatsByCategory(ctx context.Context, userID int64, from, to *time.Time) ([]domain.CategoryStats, error) {
	if m.getStatsByCategoryFn == nil {
		return nil, nil
	}

	return m.getStatsByCategoryFn(ctx, userID, from, to)
}

func (m *transactionRepositoryMock) GetMonthlyStats(ctx context.Context, userID int64, year int) ([]domain.MonthlyStats, error) {
	if m.getMonthlyStatsFn == nil {
		return nil, nil
	}

	return m.getMonthlyStatsFn(ctx, userID, year)
}

func (m *transactionRepositoryMock) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	return m.CreateTransaction(ctx, tx)
}

func (m *transactionRepositoryMock) List(ctx context.Context, filter domain.TransactionFilter) ([]domain.Transaction, error) {
	return nil, nil
}

func (m *transactionRepositoryMock) Aggregate(ctx context.Context, filter domain.TransactionFilter) (domain.TransactionStats, error) {
	return domain.TransactionStats{}, nil
}

func TestTransactionService_AddTransaction(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var saved domain.Transaction

		repo := &transactionRepositoryMock{
			createTransactionFn: func(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
				saved = tx
				tx.ID = 10
				return tx, nil
			},
		}

		svc := NewTransactionService(repo)

		input := domain.Transaction{
			AccountID:   1,
			Amount:      1500,
			Category:    "salary",
			Type:        domain.TransactionTypeIncome,
			Date:        time.Date(2026, time.March, 1, 10, 0, 0, 0, time.UTC),
			Currency:    "usd",
			Description: "march salary",
		}

		result, err := svc.AddTransaction(context.Background(), input)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if result.ID != 10 {
			t.Fatalf("expected ID 10, got %d", result.ID)
		}

		if saved.AccountID != input.AccountID {
			t.Fatalf("expected account_id %d, got %d", input.AccountID, saved.AccountID)
		}

		if saved.CreatedAt.IsZero() {
			t.Fatal("expected created_at to be set")
		}

		if saved.UpdatedAt.IsZero() {
			t.Fatal("expected updated_at to be set")
		}

		if saved.Date.IsZero() {
			t.Fatal("expected date to be set")
		}
	})

	t.Run("validation error", func(t *testing.T) {
		repo := &transactionRepositoryMock{}
		svc := NewTransactionService(repo)

		_, err := svc.AddTransaction(context.Background(), domain.Transaction{
			AccountID: 0,
			Amount:    100,
			Category:  "food",
			Type:      domain.TransactionTypeExpense,
			Currency:  "USD",
		})
		if !errors.Is(err, ErrInvalidTransaction) {
			t.Fatalf("expected ErrInvalidTransaction, got %v", err)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("repository failed")
		repo := &transactionRepositoryMock{
			createTransactionFn: func(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
				return domain.Transaction{}, expectedErr
			},
		}

		svc := NewTransactionService(repo)

		_, err := svc.AddTransaction(context.Background(), domain.Transaction{
			AccountID: 1,
			Amount:    250,
			Category:  "food",
			Type:      domain.TransactionTypeExpense,
			Date:      time.Date(2026, time.March, 10, 12, 0, 0, 0, time.UTC),
			Currency:  "USD",
		})
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})
}

func TestTransactionService_CalculateStats(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		expected := []domain.MonthlyStats{
			{
				Month:             1,
				TransactionsCount: 3,
				IncomeAmount:      3000,
				ExpenseAmount:     1200,
				NetAmount:         1800,
				Currency:          "USD",
			},
		}

		repo := &transactionRepositoryMock{
			getMonthlyStatsFn: func(ctx context.Context, userID int64, year int) ([]domain.MonthlyStats, error) {
				if userID != 5 {
					t.Fatalf("expected userID 5, got %d", userID)
				}
				if year != 2026 {
					t.Fatalf("expected year 2026, got %d", year)
				}

				return expected, nil
			},
		}

		svc := NewTransactionService(repo)

		result, err := svc.CalculateStats(context.Background(), 5, 2026)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if len(result) != 1 {
			t.Fatalf("expected 1 item, got %d", len(result))
		}

		if result[0].NetAmount != expected[0].NetAmount {
			t.Fatalf("expected net amount %d, got %d", expected[0].NetAmount, result[0].NetAmount)
		}
	})

	t.Run("validation error", func(t *testing.T) {
		repo := &transactionRepositoryMock{}
		svc := NewTransactionService(repo)

		_, err := svc.CalculateStats(context.Background(), 0, 2026)
		if !errors.Is(err, ErrInvalidTransaction) {
			t.Fatalf("expected ErrInvalidTransaction, got %v", err)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("stats failed")
		repo := &transactionRepositoryMock{
			getMonthlyStatsFn: func(ctx context.Context, userID int64, year int) ([]domain.MonthlyStats, error) {
				return nil, expectedErr
			},
		}

		svc := NewTransactionService(repo)

		_, err := svc.CalculateStats(context.Background(), 2, 2026)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected repository error, got %v", err)
		}
	})
}
