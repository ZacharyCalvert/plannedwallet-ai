package models

import "time"

const (
	BudgetTypeSpend  = "spend"
	BudgetTypeLedger = "ledger"
)

// Budget represents a user-defined decoupled budget configuration.
type Budget struct {
	ID                  string    `json:"id"`
	UserID              string    `json:"user_id"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	BudgetType          string    `json:"budget_type"`
	DailySpendLimit     float64   `json:"daily_spend_limit"`
	StartDate           *string   `json:"start_date,omitempty"`
	AccountIDs          []string  `json:"account_ids"`
	ExcludedCategoryIDs []string  `json:"excluded_category_ids"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// BudgetRequest represents the payload for creating or updating a budget.
type BudgetRequest struct {
	Name                string   `json:"name" binding:"required"`
	Description         string   `json:"description"`
	BudgetType          string   `json:"budget_type"`
	DailySpendLimit     float64  `json:"daily_spend_limit" binding:"required"`
	StartDate           *string  `json:"start_date"`
	AsOfDate            string   `json:"as_of_date"`
	AccountIDs          []string `json:"account_ids"`
	ExcludedCategoryIDs []string `json:"excluded_category_ids"`
}

// BudgetResponse represents the API representation of a budget configuration.
type BudgetResponse struct {
	ID                  string    `json:"id"`
	UserID              string    `json:"user_id"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	BudgetType          string    `json:"budget_type"`
	DailySpendLimit     float64   `json:"daily_spend_limit"`
	StartDate           *string   `json:"start_date,omitempty"`
	AccountIDs          []string  `json:"account_ids"`
	ExcludedCategoryIDs []string  `json:"excluded_category_ids"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// BudgetLedgerEntry represents an independent, mutable entry in a Budget by Ledger.
type BudgetLedgerEntry struct {
	ID              string    `json:"id"`
	BudgetID        string    `json:"budget_id"`
	SourceAccountID *string   `json:"source_account_id,omitempty"`
	CategoryID      *string   `json:"category_id,omitempty"`
	Amount          float64   `json:"amount"`
	EntryDate       string    `json:"entry_date"`
	Entity          string    `json:"entity"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// BudgetLedgerEntryRequest represents the payload for creating or updating a ledger entry.
type BudgetLedgerEntryRequest struct {
	SourceAccountID *string `json:"source_account_id"`
	CategoryID      *string `json:"category_id"`
	Amount          float64 `json:"amount" binding:"required"`
	EntryDate       string  `json:"entry_date" binding:"required"`
	Entity          string  `json:"entity"`
	Description     string  `json:"description"`
}

// BudgetLedgerEntryResponse represents the API representation of a budget ledger entry.
type BudgetLedgerEntryResponse struct {
	ID              string    `json:"id"`
	BudgetID        string    `json:"budget_id"`
	SourceAccountID *string   `json:"source_account_id,omitempty"`
	CategoryID      *string   `json:"category_id,omitempty"`
	Amount          float64   `json:"amount"`
	EntryDate       string    `json:"entry_date"`
	Entity          string    `json:"entity"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
