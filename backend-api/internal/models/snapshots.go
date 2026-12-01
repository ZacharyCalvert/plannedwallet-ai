package models

import (
	"time"
)

// AccountSnapshot represents a point-in-time valuation for a snapshot account.
type AccountSnapshot struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"account_id"`
	Value        float64   `json:"value"`
	SnapshotDate string    `json:"snapshot_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AccountSnapshotCreateRequest represents payload to create a snapshot valuation.
type AccountSnapshotCreateRequest struct {
	Value        *float64 `json:"value" binding:"required"`
	SnapshotDate string   `json:"snapshot_date" binding:"required"`
}

// AccountSnapshotUpdateRequest represents payload to update a snapshot valuation.
type AccountSnapshotUpdateRequest struct {
	Value        *float64 `json:"value" binding:"required"`
	SnapshotDate *string  `json:"snapshot_date,omitempty"`
}

// AccountSnapshotResponse represents a snapshot valuation returned by the API.
type AccountSnapshotResponse struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"account_id"`
	Value        float64   `json:"value"`
	SnapshotDate string    `json:"snapshot_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AccountSnapshotFlow represents a money-in (positive) or money-out (negative) cash flow on a snapshot account.
type AccountSnapshotFlow struct {
	ID          string    `json:"id"`
	AccountID   string    `json:"account_id"`
	Amount      float64   `json:"amount"`
	FlowDate    string    `json:"flow_date"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AccountSnapshotFlowCreateRequest represents payload to record a snapshot cash flow.
type AccountSnapshotFlowCreateRequest struct {
	Amount      *float64 `json:"amount" binding:"required"`
	FlowDate    string   `json:"flow_date" binding:"required"`
	Description string   `json:"description"`
}

// AccountSnapshotFlowUpdateRequest represents payload to update a snapshot cash flow.
type AccountSnapshotFlowUpdateRequest struct {
	Amount      *float64 `json:"amount" binding:"required"`
	FlowDate    *string  `json:"flow_date,omitempty"`
	Description *string  `json:"description,omitempty"`
}

// AccountSnapshotFlowResponse represents a snapshot cash flow returned by the API.
type AccountSnapshotFlowResponse struct {
	ID          string    `json:"id"`
	AccountID   string    `json:"account_id"`
	Amount      float64   `json:"amount"`
	FlowDate    string    `json:"flow_date"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
