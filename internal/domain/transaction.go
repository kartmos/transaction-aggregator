package domain

import "time"

type TransactionType string

const (
	TransactionTypeIncome   TransactionType = "income"
	TransactionTypeExpense  TransactionType = "expense"
	TransactionTypeTransfer TransactionType = "transfer"
)

type Transaction struct {
	ID          int64           `json:"id"`
	AccountID   int64           `json:"account_id"`
	Amount      int64           `json:"amount"`
	Category    string          `json:"category"`
	Type        TransactionType `json:"type"`
	Date        time.Time       `json:"date"`
	Currency    string          `json:"currency"`
	Description string          `json:"description"`
	ExternalRef string          `json:"external_ref,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type TransactionFilter struct {
	AccountID int64
	Category  string
	Type      TransactionType
	From      *time.Time
	To        *time.Time
}

type TransactionStats struct {
	Count       int64  `json:"count"`
	TotalAmount int64  `json:"total_amount"`
	Currency    string `json:"currency"`
	AccountID   int64  `json:"account_id,omitempty"`
	Category    string `json:"category,omitempty"`
	Type        string `json:"type,omitempty"`
	PeriodStart string `json:"period_start,omitempty"`
	PeriodEnd   string `json:"period_end,omitempty"`
}

type CategoryStats struct {
	Category          string `json:"category"`
	TransactionsCount int64  `json:"transactions_count"`
	TotalAmount       int64  `json:"total_amount"`
	Currency          string `json:"currency"`
}

type MonthlyStats struct {
	Month             int    `json:"month"`
	TransactionsCount int64  `json:"transactions_count"`
	IncomeAmount      int64  `json:"income_amount"`
	ExpenseAmount     int64  `json:"expense_amount"`
	NetAmount         int64  `json:"net_amount"`
	Currency          string `json:"currency"`
}
