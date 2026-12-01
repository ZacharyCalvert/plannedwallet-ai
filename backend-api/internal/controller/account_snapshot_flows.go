package controller

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

var (
	ErrSnapshotFlowNotFound = NewAppError(http.StatusNotFound, "SNAPSHOT_FLOW_NOT_FOUND", "Snapshot cash flow record not found.")
)

func validateSnapshotFlowDate(dateStr string) error {
	if strings.TrimSpace(dateStr) == "" {
		return NewAppError(http.StatusBadRequest, "MISSING_FLOW_DATE", "flow_date is required.")
	}
	if _, err := time.Parse("2006-01-02", dateStr); err != nil {
		return NewAppError(http.StatusBadRequest, "INVALID_FLOW_DATE", "flow_date must be formatted as YYYY-MM-DD.")
	}
	return nil
}

func validateSnapshotFlowAmount(amount *float64) error {
	if amount == nil {
		return NewAppError(http.StatusBadRequest, "MISSING_AMOUNT", "Flow amount is required.")
	}
	if math.IsNaN(*amount) || math.IsInf(*amount, 0) || *amount == 0 {
		return NewAppError(http.StatusBadRequest, "INVALID_AMOUNT", "Flow amount must be a non-zero finite number.")
	}
	return nil
}

func normalizeSnapshotFlowDescription(raw string) (string, error) {
	desc := strings.TrimSpace(raw)
	if utf8.RuneCountInString(desc) > 255 {
		return "", NewAppError(http.StatusBadRequest, "DESCRIPTION_TOO_LONG", "Description must be 255 characters or fewer.")
	}
	return desc, nil
}

func isCashFlowAccountType(accType string) bool {
	return accType == "snapshot" || accType == "asset" || accType == "assets"
}

func (c *Controller) verifyCashFlowAccount(ctx context.Context, userID, accountID string, required models.AccessLevel) (*models.Account, error) {
	if err := validateUUID(accountID, "accountId"); err != nil {
		return nil, err
	}
	acc, err := c.verifyAccountAccess(ctx, userID, accountID, required)
	if err != nil {
		return nil, err
	}
	if !isCashFlowAccountType(acc.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Cash flow tracking is only supported on snapshot and asset accounts.")
	}
	return acc, nil
}

func (c *Controller) verifyPremiumSnapshotAccount(ctx context.Context, userID, accountID string, required models.AccessLevel) (*models.Account, error) {
	isSub, err := c.resolveSubscriberStatus(ctx, userID)
	if err != nil {
		trace.LogError(ctx, err, "Failed to verify subscriber status for snapshot flows: %s", userID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Error verifying subscriber status.")
	}
	if !isSub {
		return nil, NewAppError(http.StatusForbidden, "PREMIUM_REQUIRED", "Cash flow tracking is available to premium subscribers only.")
	}
	return c.verifyCashFlowAccount(ctx, userID, accountID, required)
}

func toAccountSnapshotFlowResponse(f *models.AccountSnapshotFlow) *models.AccountSnapshotFlowResponse {
	return &models.AccountSnapshotFlowResponse{
		ID:          f.ID,
		AccountID:   f.AccountID,
		Amount:      f.Amount,
		FlowDate:    f.FlowDate,
		Description: f.Description,
		CreatedAt:   f.CreatedAt,
		UpdatedAt:   f.UpdatedAt,
	}
}

// CreateAccountSnapshotFlow records a money-in (positive) or money-out (negative) flow on a snapshot account.
func (c *Controller) CreateAccountSnapshotFlow(ctx context.Context, userID, accountID string, req models.AccountSnapshotFlowCreateRequest) (*models.AccountSnapshotFlowResponse, error) {
	if _, err := c.verifyPremiumSnapshotAccount(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	if err := validateSnapshotFlowAmount(req.Amount); err != nil {
		return nil, err
	}
	if err := validateSnapshotFlowDate(req.FlowDate); err != nil {
		return nil, err
	}
	desc, err := normalizeSnapshotFlowDescription(req.Description)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	flow := &models.AccountSnapshotFlow{
		ID:          uuid.New().String(),
		AccountID:   accountID,
		Amount:      *req.Amount,
		FlowDate:    req.FlowDate,
		Description: desc,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.repo.CreateAccountSnapshotFlow(ctx, flow); err != nil {
		trace.LogError(ctx, err, "Failed to record snapshot cash flow for account %s", accountID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to record snapshot cash flow.")
	}
	trace.LogInfo(ctx, "Snapshot cash flow for account %s recorded: %v on %s", accountID, *req.Amount, req.FlowDate)
	return toAccountSnapshotFlowResponse(flow), nil
}

// ListAccountSnapshotFlows retrieves chronological cash flows for a snapshot account.
func (c *Controller) ListAccountSnapshotFlows(ctx context.Context, userID, accountID string, startDate, endDate *string) ([]*models.AccountSnapshotFlowResponse, error) {
	if _, err := c.verifyPremiumSnapshotAccount(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	if err := validateOptionalFlowDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	flows, err := c.repo.ListAccountSnapshotFlows(ctx, accountID, startDate, endDate)
	if err != nil {
		trace.LogError(ctx, err, "Failed to list snapshot cash flows for account %s", accountID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve snapshot cash flows.")
	}
	res := make([]*models.AccountSnapshotFlowResponse, 0, len(flows))
	for _, f := range flows {
		res = append(res, toAccountSnapshotFlowResponse(f))
	}
	return res, nil
}

func validateOptionalFlowDateRange(startDate, endDate *string) error {
	if startDate != nil && *startDate != "" {
		if err := validateSnapshotFlowDate(*startDate); err != nil {
			return err
		}
	}
	if endDate != nil && *endDate != "" {
		if err := validateSnapshotFlowDate(*endDate); err != nil {
			return err
		}
	}
	return nil
}

// GetAccountSnapshotFlow retrieves a specific cash flow record by ID.
func (c *Controller) GetAccountSnapshotFlow(ctx context.Context, userID, accountID, flowID string) (*models.AccountSnapshotFlowResponse, error) {
	if _, err := c.verifyPremiumSnapshotAccount(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	if err := validateUUID(flowID, "flowId"); err != nil {
		return nil, err
	}
	flow, err := c.repo.GetAccountSnapshotFlowByID(ctx, accountID, flowID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSnapshotFlowNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve snapshot cash flow.")
	}
	return toAccountSnapshotFlowResponse(flow), nil
}

func applySnapshotFlowUpdate(flow *models.AccountSnapshotFlow, req models.AccountSnapshotFlowUpdateRequest) error {
	if req.FlowDate != nil && *req.FlowDate != "" {
		if err := validateSnapshotFlowDate(*req.FlowDate); err != nil {
			return err
		}
		flow.FlowDate = *req.FlowDate
	}
	if req.Description != nil {
		desc, err := normalizeSnapshotFlowDescription(*req.Description)
		if err != nil {
			return err
		}
		flow.Description = desc
	}
	flow.Amount = *req.Amount
	flow.UpdatedAt = time.Now().UTC()
	return nil
}

// UpdateAccountSnapshotFlow updates an existing snapshot cash flow record.
func (c *Controller) UpdateAccountSnapshotFlow(ctx context.Context, userID, accountID, flowID string, req models.AccountSnapshotFlowUpdateRequest) (*models.AccountSnapshotFlowResponse, error) {
	if _, err := c.verifyPremiumSnapshotAccount(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	if err := validateUUID(flowID, "flowId"); err != nil {
		return nil, err
	}
	if err := validateSnapshotFlowAmount(req.Amount); err != nil {
		return nil, err
	}
	flow, err := c.repo.GetAccountSnapshotFlowByID(ctx, accountID, flowID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSnapshotFlowNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve snapshot cash flow.")
	}
	if err := applySnapshotFlowUpdate(flow, req); err != nil {
		return nil, err
	}
	if err := c.repo.UpdateAccountSnapshotFlow(ctx, flow); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSnapshotFlowNotFound
		}
		trace.LogError(ctx, err, "Failed to update snapshot cash flow %s", flowID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update snapshot cash flow.")
	}
	trace.LogInfo(ctx, "Snapshot cash flow %s for account %s updated to %v", flowID, accountID, flow.Amount)
	return toAccountSnapshotFlowResponse(flow), nil
}

// DeleteAccountSnapshotFlow removes a cash flow record from a snapshot account.
func (c *Controller) DeleteAccountSnapshotFlow(ctx context.Context, userID, accountID, flowID string) error {
	if _, err := c.verifyPremiumSnapshotAccount(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := validateUUID(flowID, "flowId"); err != nil {
		return err
	}
	if err := c.repo.DeleteAccountSnapshotFlow(ctx, accountID, flowID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrSnapshotFlowNotFound
		}
		trace.LogError(ctx, err, "Failed to delete snapshot cash flow %s", flowID)
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete snapshot cash flow.")
	}
	trace.LogInfo(ctx, "Snapshot cash flow %s removed from account %s", flowID, accountID)
	return nil
}
