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
	AccountIDs          []string  `json:"account_ids"`
	ExcludedCategoryIDs []string  `json:"excluded_category_ids"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}
