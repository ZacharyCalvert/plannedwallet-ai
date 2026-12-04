package models

import (
	"encoding/json"
	"time"
)

// NullableFloat64 distinguishes omitted JSON fields from explicit null or float values.
type NullableFloat64 struct {
	Set   bool
	Value *float64
}

func (n *NullableFloat64) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	n.Value = &v
	return nil
}

// LoanDetails holds 1:1 loan origination and optional mid-term tracking baseline metadata.
type LoanDetails struct {
	AccountID              string    `json:"-"`
	StartDate              string    `json:"start_date"`
	OriginalPrincipal      float64   `json:"original_principal"`
	TrackingStartDate      *string   `json:"tracking_start_date"`
	TrackingStartPrincipal *float64  `json:"tracking_start_principal"`
	LastPaidDate           *string   `json:"last_paid_date"`
	CreatedAt              time.Time `json:"-"`
	UpdatedAt              time.Time `json:"-"`
}

// LoanDetailsRequest represents loan metadata supplied when creating a loan account.
type LoanDetailsRequest struct {
	StartDate              string   `json:"start_date"`
	OriginalPrincipal      float64  `json:"original_principal"`
	TrackingStartDate      *string  `json:"tracking_start_date,omitempty"`
	TrackingStartPrincipal *float64 `json:"tracking_start_principal,omitempty"`
	LastPaidDate           *string  `json:"last_paid_date,omitempty"`
}

// LoanDetailsPatchRequest represents partial updates to loan metadata via PATCH /accounts/{id}.
type LoanDetailsPatchRequest struct {
	StartDate              *string         `json:"start_date,omitempty"`
	OriginalPrincipal      *float64        `json:"original_principal,omitempty"`
	TrackingStartDate      NullableString  `json:"tracking_start_date,omitempty"`
	TrackingStartPrincipal NullableFloat64 `json:"tracking_start_principal,omitempty"`
	LastPaidDate           NullableString  `json:"last_paid_date,omitempty"`
}

// LoanRecord represents a single payment and principal-remaining observation on a loan account.
type LoanRecord struct {
	ID                 string    `json:"id"`
	AccountID          string    `json:"account_id"`
	PaymentDate        string    `json:"payment_date"`
	PaymentAmount      float64   `json:"payment_amount"`
	PrincipalRemaining float64   `json:"principal_remaining"`
	Description        string    `json:"description"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// LoanRecordRequest represents payload for creating or updating a loan ledger record.
type LoanRecordRequest struct {
	PaymentDate        string  `json:"payment_date" binding:"required"`
	PaymentAmount      float64 `json:"payment_amount"`
	PrincipalRemaining float64 `json:"principal_remaining"`
	Description        string  `json:"description"`
	AdvanceAlert       bool    `json:"advance_alert,omitempty"`
}

// LoanRecordResponse represents a loan ledger record returned by the API.
type LoanRecordResponse struct {
	ID                 string    `json:"id"`
	AccountID          string    `json:"account_id"`
	PaymentDate        string    `json:"payment_date"`
	PaymentAmount      float64   `json:"payment_amount"`
	PrincipalRemaining float64   `json:"principal_remaining"`
	Description        string    `json:"description"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// LoanRecordCreateResponse returns the created loan record alongside the updated loan account.
type LoanRecordCreateResponse struct {
	Record  *LoanRecordResponse `json:"record"`
	Account *AccountResponse    `json:"account"`
}
