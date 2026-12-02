package models

import "time"

// Budget domain model tracking daily spending limits against transactional accounts and recurring schedules.
type Budget struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	StartDate        string    `json:"start_date"`
	CustomDailySpend *float64  `json:"custom_daily_spend"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// BudgetAccount links a transactional account (checking, savings, or credit card) to a budget.
type BudgetAccount struct {
	ID        string    `json:"id"`
	BudgetID  string    `json:"budget_id"`
	AccountID string    `json:"account_id"`
	CreatedAt time.Time `json:"created_at"`
}

// BudgetRecurringTransaction links a recurring bill or income to a budget.
type BudgetRecurringTransaction struct {
	ID                     string    `json:"id"`
	BudgetID               string    `json:"budget_id"`
	RecurringTransactionID string    `json:"recurring_transaction_id"`
	CreatedAt              time.Time `json:"created_at"`
}

// BudgetHistoryEntry stores an active or historical daily budget period.
type BudgetHistoryEntry struct {
	ID              string    `json:"id"`
	BudgetID        string    `json:"budget_id"`
	StartDate       string    `json:"start_date"`
	EndDate         *string   `json:"end_date"`
	DailyIncome     float64   `json:"daily_income"`
	DailyBills      float64   `json:"daily_bills"`
	DailySpendLimit float64   `json:"daily_spend_limit"`
	CreatedAt       time.Time `json:"created_at"`
}

// BudgetCreateRequest creates a new budget with linked accounts, recurring bills/incomes, and optional custom daily limit.
type BudgetCreateRequest struct {
	Name                    string   `json:"name" binding:"required,min=1,max=100"`
	Description             string   `json:"description" binding:"max=255"`
	StartDate               string   `json:"start_date,omitempty"`
	CustomDailySpend        *float64 `json:"custom_daily_spend"`
	AccountIDs              []string `json:"account_ids"`
	RecurringTransactionIDs []string `json:"recurring_transaction_ids"`
}

// BudgetUpdateRequest updates a budget's metadata and optional explicit daily spend limit.
type BudgetUpdateRequest struct {
	Name             string   `json:"name" binding:"required,min=1,max=100"`
	Description      string   `json:"description" binding:"max=255"`
	CustomDailySpend *float64 `json:"custom_daily_spend"`
	AsOfDate         string   `json:"as_of_date,omitempty"`
}

// BudgetAccountLinkRequest links a transactional account to a budget.
type BudgetAccountLinkRequest struct {
	AccountID string `json:"account_id" binding:"required"`
}

// BudgetRecurringLinkRequest links a recurring transaction to a budget with optional fallback custom daily spend.
type BudgetRecurringLinkRequest struct {
	RecurringTransactionID string   `json:"recurring_transaction_id" binding:"required"`
	CustomDailySpend       *float64 `json:"custom_daily_spend,omitempty"`
	AsOfDate               string   `json:"as_of_date,omitempty"`
}

// BudgetResponse represents a budget summary returned by list/create/update endpoints.
type BudgetResponse struct {
	ID                      string    `json:"id"`
	UserID                  string    `json:"user_id"`
	Name                    string    `json:"name"`
	Description             string    `json:"description"`
	StartDate               string    `json:"start_date"`
	CustomDailySpend        *float64  `json:"custom_daily_spend"`
	DailyIncome             float64   `json:"daily_income"`
	DailyBills              float64   `json:"daily_bills"`
	DailySpendLimit         float64   `json:"daily_spend_limit"`
	AccountIDs              []string  `json:"account_ids"`
	RecurringTransactionIDs []string  `json:"recurring_transaction_ids"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// BudgetDailyPoint represents a single calendar day in a budget's daily spending and variance timeline.
type BudgetDailyPoint struct {
	Date                  string  `json:"date"`
	DailyLimit            float64 `json:"daily_limit"`
	DailyIncome           float64 `json:"daily_income"`
	DailyBills            float64 `json:"daily_bills"`
	Spend                 float64 `json:"spend"`
	DayVariance           float64 `json:"day_variance"`
	CumulativeVariance    float64 `json:"cumulative_variance"`
	CumulativeNetSavings  float64 `json:"cumulative_net_savings"`
	UnderBudgetDaily      bool    `json:"under_budget_daily"`
	UnderBudgetCumulative bool    `json:"under_budget_cumulative"`
}

// BudgetViewResponse is the full analytical view of a budget, including history, daily points, and summary metrics.
type BudgetViewResponse struct {
	Budget                BudgetResponse                 `json:"budget"`
	Accounts              []AccountResponse              `json:"accounts"`
	RecurringTransactions []RecurringTransactionResponse `json:"recurring_transactions"`
	History               []BudgetHistoryEntry           `json:"history"`
	DailyPoints           []BudgetDailyPoint             `json:"daily_points"`
	TotalDays             int                            `json:"total_days"`
	DaysUnderDaily        int                            `json:"days_under_daily"`
	DaysFailedDaily       int                            `json:"days_failed_daily"`
	DaysUnderCumulative   int                            `json:"days_under_cumulative"`
	DaysFailedCumulative  int                            `json:"days_failed_cumulative"`
	TotalVariance         float64                        `json:"total_variance"`
	TotalNetSavings       float64                        `json:"total_net_savings"`
}
