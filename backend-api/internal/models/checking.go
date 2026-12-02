package models

import (
	"time"
)

// CheckingRecord domain model
type CheckingRecord struct {
	ID                     string    `json:"id"`
	AccountID              string    `json:"account_id"`
	CategoryID             *string   `json:"category_id"`
	ReconcileReportID      *string   `json:"reconcile_report_id"`
	RecurringTransactionID *string   `json:"recurring_transaction_id"`
	ExcludeFromBudget      bool      `json:"exclude_from_budget"`
	Value                  float64   `json:"value"`
	DateSent               string    `json:"date_sent"`
	DateCleared            *string   `json:"date_cleared"`
	Entity                 string    `json:"entity"`
	Description            string    `json:"description"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// MaxBulkCheckingRecords is the hard maximum number of records accepted in a single bulk upload request.
const MaxBulkCheckingRecords = 1000

// CheckingRecordCreateRequest represents payload to create a checking record.
type CheckingRecordCreateRequest struct {
	Value                  *float64 `json:"value" binding:"required"`
	DateSent               string   `json:"date_sent" binding:"required"`
	DateCleared            *string  `json:"date_cleared"`
	CategoryID             *string  `json:"category_id"`
	RecurringTransactionID *string  `json:"recurring_transaction_id"`
	ExcludeFromBudget      *bool    `json:"exclude_from_budget"`
	Entity                 string   `json:"entity" binding:"required,min=1,max=255"`
	Description            string   `json:"description" binding:"max=500"`
}

// CheckingRecordBulkCreateRequest represents payload to bulk create checking records (max 1000).
type CheckingRecordBulkCreateRequest struct {
	Records []CheckingRecordCreateRequest `json:"records" binding:"required"`
}

// CheckingRecordBulkCreateResponse represents the result of a bulk checking record creation.
type CheckingRecordBulkCreateResponse struct {
	CreatedCount int                      `json:"created_count"`
	Records      []CheckingRecordResponse `json:"records"`
}

// CheckingRecordUpdateRequest represents payload to fully update a checking record.
type CheckingRecordUpdateRequest struct {
	Value                  *float64 `json:"value" binding:"required"`
	DateSent               string   `json:"date_sent" binding:"required"`
	DateCleared            *string  `json:"date_cleared"`
	CategoryID             *string  `json:"category_id"`
	RecurringTransactionID *string  `json:"recurring_transaction_id"`
	ExcludeFromBudget      *bool    `json:"exclude_from_budget"`
	Entity                 string   `json:"entity" binding:"required,min=1,max=255"`
	Description            string   `json:"description" binding:"max=500"`
}

// CheckingRecordPatchRequest represents payload to partially update a checking record.
type CheckingRecordPatchRequest struct {
	Value                  *float64 `json:"value,omitempty"`
	DateSent               *string  `json:"date_sent,omitempty"`
	DateCleared            *string  `json:"date_cleared,omitempty"`
	CategoryID             *string  `json:"category_id,omitempty"`
	RecurringTransactionID *string  `json:"recurring_transaction_id,omitempty"`
	ExcludeFromBudget      *bool    `json:"exclude_from_budget,omitempty"`
	Entity                 *string  `json:"entity,omitempty"`
	Description            *string  `json:"description,omitempty"`
}

// CheckingRecordResponse represents the checking record returned by the API.
type CheckingRecordResponse struct {
	ID                     string    `json:"id"`
	AccountID              string    `json:"account_id"`
	CategoryID             *string   `json:"category_id"`
	ReconcileReportID      *string   `json:"reconcile_report_id"`
	RecurringTransactionID *string   `json:"recurring_transaction_id"`
	ExcludeFromBudget      bool      `json:"exclude_from_budget"`
	Value                  float64   `json:"value"`
	DateSent               string    `json:"date_sent"`
	DateCleared            *string   `json:"date_cleared"`
	Entity                 string    `json:"entity"`
	Description            string    `json:"description"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// ReconcileReport domain model representing a completed account reconciliation.
type ReconcileReport struct {
	ID              string    `json:"id"`
	AccountID       string    `json:"account_id"`
	Name            string    `json:"name"`
	ReportDate      string    `json:"report_date"`
	StartingBalance float64   `json:"starting_balance"`
	EndingBalance   float64   `json:"ending_balance"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ReconcileReportCreateRequest represents payload to create a reconcile report.
type ReconcileReportCreateRequest struct {
	Name            string   `json:"name" binding:"max=100"`
	ReportDate      string   `json:"report_date" binding:"required"`
	StartingBalance *float64 `json:"starting_balance" binding:"required"`
	EndingBalance   *float64 `json:"ending_balance" binding:"required"`
	RecordIDs       []string `json:"record_ids" binding:"required"`
}

// ReconcileReportResponse represents a reconcile report returned by the API.
type ReconcileReportResponse struct {
	ID              string                   `json:"id"`
	AccountID       string                   `json:"account_id"`
	Name            string                   `json:"name"`
	ReportDate      string                   `json:"report_date"`
	StartingBalance float64                  `json:"starting_balance"`
	EndingBalance   float64                  `json:"ending_balance"`
	RecordCount     int                      `json:"record_count"`
	RecordIDs       []string                 `json:"record_ids"`
	Records         []CheckingRecordResponse `json:"records"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}
