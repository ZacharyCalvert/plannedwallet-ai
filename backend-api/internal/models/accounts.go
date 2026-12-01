package models

import (
	"time"
)

// AccessLevel represents the permission level granted to an account.
type AccessLevel string

const (
	AccessLevelRead  AccessLevel = "read"
	AccessLevelEdit  AccessLevel = "edit"
	AccessLevelAdmin AccessLevel = "admin"
)

var ValidAccessLevels = map[AccessLevel]bool{
	AccessLevelRead:  true,
	AccessLevelEdit:  true,
	AccessLevelAdmin: true,
}

// Account domain model
type Account struct {
	ID          string    `json:"id"`
	AdminID     string    `json:"admin_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AccountAccess domain model representing access granted to an account.
type AccountAccess struct {
	ID          string      `json:"id"`
	AccountID   string      `json:"account_id"`
	UserID      string      `json:"user_id"`
	AccessLevel AccessLevel `json:"access_level"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// AccountCreationRequest represents the request to create a financial account.
type AccountCreationRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Type        string `json:"type" binding:"required"`
	Description string `json:"description" binding:"required,min=1,max=255"`
}

// AccountPatchRequest represents the payload to patch an account's name and/or description.
type AccountPatchRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// AccountResponse represents the account returned by the API.
type AccountResponse struct {
	ID          string    `json:"id"`
	AdminID     string    `json:"admin_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AccountAccessResponse represents the access grant returned by the API.
type AccountAccessResponse struct {
	ID          string      `json:"id"`
	AccountID   string      `json:"account_id"`
	UserID      string      `json:"user_id"`
	AccessLevel AccessLevel `json:"access_level"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// AccountAccessGrantRequest represents the request to grant or update user access to an account.
type AccountAccessGrantRequest struct {
	UserID      string      `json:"user_id" binding:"required"`
	AccessLevel AccessLevel `json:"access_level" binding:"required"`
}

// Category represents a transaction category (global if UserID is nil, or user-scoped).
type Category struct {
	ID        string    `json:"id"`
	UserID    *string   `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CategoryCreateRequest represents payload to create a user-scoped category.
type CategoryCreateRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}

// CategoryResponse represents a category returned by the API.
type CategoryResponse struct {
	ID        string    `json:"id"`
	UserID    *string   `json:"user_id"`
	Name      string    `json:"name"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CategoryExpenseSlice represents a single category's expense total for pie charts.
type CategoryExpenseSlice struct {
	CategoryID   *string `json:"category_id"`
	CategoryName string  `json:"category_name"`
	TotalAmount  float64 `json:"total_amount"`
	RecordCount  int     `json:"record_count"`
}

// AccountCategorySummaryResponse represents an account's expense breakdown by category.
type AccountCategorySummaryResponse struct {
	AccountID     string                 `json:"account_id"`
	TotalExpenses float64                `json:"total_expenses"`
	Categories    []CategoryExpenseSlice `json:"categories"`
}
