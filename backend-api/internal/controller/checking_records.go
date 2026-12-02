package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

// isRecordSupportedAccount returns true if the account type supports transaction records.
func isRecordSupportedAccount(accType string) bool {
	switch accType {
	case "checking", "savings", "credit card", "credit_card":
		return true
	default:
		return false
	}
}

func (c *Controller) userHasAccountAccess(ctx context.Context, account *models.Account, userID string) bool {
	if account.AdminID == userID {
		return true
	}
	access, err := c.repo.GetAccountAccess(ctx, account.ID, userID)
	return err == nil && access != nil
}

// verifyCheckingAccountAccess verifies access level and that the account supports transaction records.
func (c *Controller) verifyCheckingAccountAccess(ctx context.Context, userID, accountID string, required models.AccessLevel) (*models.Account, error) {
	account, err := c.verifyAccountAccess(ctx, userID, accountID, required)
	if err != nil {
		return nil, err
	}
	if !isRecordSupportedAccount(account.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Account does not support checking records.")
	}
	return account, nil
}

func toCheckingRecordResponse(r *models.CheckingRecord) models.CheckingRecordResponse {
	return models.CheckingRecordResponse{
		ID:                     r.ID,
		AccountID:              r.AccountID,
		CategoryID:             r.CategoryID,
		ReconcileReportID:      r.ReconcileReportID,
		RecurringTransactionID: r.RecurringTransactionID,
		ExcludeFromBudget:      r.ExcludeFromBudget,
		Value:                  r.Value,
		DateSent:               r.DateSent,
		DateCleared:            r.DateCleared,
		Entity:                 r.Entity,
		Description:            r.Description,
		CreatedAt:              r.CreatedAt,
		UpdatedAt:              r.UpdatedAt,
	}
}

func (c *Controller) resolveRecurringTxIDForUser(ctx context.Context, userID string, raw *string) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id := strings.TrimSpace(*raw)
	if err := validateUUID(id, "recurring_transaction_id"); err != nil {
		return nil, err
	}
	if _, err := c.repo.GetRecurringTransactionByID(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecurringTransactionNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify recurring transaction.")
	}
	return &id, nil
}

// CreateCheckingRecord creates a checking transaction record under the specified account.
func (c *Controller) CreateCheckingRecord(ctx context.Context, userID, accountID string, req models.CheckingRecordCreateRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	if req.Value == nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_VALUE", "Transaction value is required.")
	}
	entity := strings.TrimSpace(req.Entity)
	if entity == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
	}
	catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	rtID, err := c.resolveRecurringTxIDForUser(ctx, userID, req.RecurringTransactionID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	record := &models.CheckingRecord{
		ID:                     uuid.New().String(),
		AccountID:              accountID,
		CategoryID:             catID,
		RecurringTransactionID: rtID,
		ExcludeFromBudget:      req.ExcludeFromBudget != nil && *req.ExcludeFromBudget,
		Value:                  *req.Value,
		DateSent:               req.DateSent,
		DateCleared:            req.DateCleared,
		Entity:                 entity,
		Description:            strings.TrimSpace(req.Description),
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := c.repo.CreateCheckingRecord(ctx, record); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create checking record.")
	}

	res := toCheckingRecordResponse(record)
	return &res, nil
}

// ListCheckingRecords retrieves checking records with optional filters.
func (c *Controller) ListCheckingRecords(ctx context.Context, userID, accountID string, cleared *bool, startDate, endDate *string) ([]models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}

	records, err := c.repo.ListCheckingRecords(ctx, accountID, cleared, startDate, endDate)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve checking records.")
	}

	res := make([]models.CheckingRecordResponse, 0, len(records))
	for _, r := range records {
		res = append(res, toCheckingRecordResponse(r))
	}
	return res, nil
}

// GetCheckingRecord fetches a single checking record by ID.
func (c *Controller) GetCheckingRecord(ctx context.Context, userID, accountID, recordID string) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}

	record, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}

	res := toCheckingRecordResponse(record)
	return &res, nil
}

// UpdateCheckingRecord updates all mutable fields of an existing checking record.
func (c *Controller) UpdateCheckingRecord(ctx context.Context, userID, accountID, recordID string, req models.CheckingRecordUpdateRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}
	if req.Value == nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_VALUE", "Transaction value is required.")
	}
	entity := strings.TrimSpace(req.Entity)
	if entity == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
	}
	if err := ensureReconciledUpdateAllowed(existing, *req.Value, req.DateSent, req.DateCleared, entity); err != nil {
		return nil, err
	}
	catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	rtID, err := c.resolveRecurringTxIDForUser(ctx, userID, req.RecurringTransactionID)
	if err != nil {
		return nil, err
	}

	existing.CategoryID = catID
	existing.RecurringTransactionID = rtID
	if req.ExcludeFromBudget != nil {
		existing.ExcludeFromBudget = *req.ExcludeFromBudget
	}
	existing.Value = *req.Value
	existing.DateSent = req.DateSent
	existing.DateCleared = req.DateCleared
	existing.Entity = entity
	existing.Description = strings.TrimSpace(req.Description)
	existing.UpdatedAt = time.Now().UTC()

	if err := c.repo.UpdateCheckingRecord(ctx, existing); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update record.")
	}

	res := toCheckingRecordResponse(existing)
	return &res, nil
}

func (c *Controller) applyCheckingRecordPatch(ctx context.Context, userID string, existing *models.CheckingRecord, req models.CheckingRecordPatchRequest) error {
	if err := ensureReconciledPatchAllowed(existing, req); err != nil {
		return err
	}
	if req.Value != nil {
		existing.Value = *req.Value
	}
	if req.DateSent != nil {
		existing.DateSent = *req.DateSent
	}
	if req.DateCleared != nil {
		if *req.DateCleared != "" {
			existing.DateCleared = req.DateCleared
		} else {
			existing.DateCleared = nil
		}
	}
	if req.CategoryID != nil {
		catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
		if err != nil {
			return err
		}
		existing.CategoryID = catID
	}
	if err := c.applyCheckingRecordBudgetPatch(ctx, userID, existing, req); err != nil {
		return err
	}
	if req.Entity != nil {
		entity := strings.TrimSpace(*req.Entity)
		if entity == "" {
			return NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
		}
		existing.Entity = entity
	}
	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}
	existing.UpdatedAt = time.Now().UTC()
	return nil
}

func (c *Controller) applyCheckingRecordBudgetPatch(ctx context.Context, userID string, existing *models.CheckingRecord, req models.CheckingRecordPatchRequest) error {
	if req.RecurringTransactionID != nil {
		rtID, err := c.resolveRecurringTxIDForUser(ctx, userID, req.RecurringTransactionID)
		if err != nil {
			return err
		}
		existing.RecurringTransactionID = rtID
	}
	if req.ExcludeFromBudget != nil {
		existing.ExcludeFromBudget = *req.ExcludeFromBudget
	}
	return nil
}

// PatchCheckingRecord partially updates an existing checking record.
func (c *Controller) PatchCheckingRecord(ctx context.Context, userID, accountID, recordID string, req models.CheckingRecordPatchRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}

	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}

	if err := c.applyCheckingRecordPatch(ctx, userID, existing, req); err != nil {
		return nil, err
	}

	if err := c.repo.UpdateCheckingRecord(ctx, existing); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update record.")
	}

	res := toCheckingRecordResponse(existing)
	return &res, nil
}

// DeleteCheckingRecord deletes a checking record.
func (c *Controller) DeleteCheckingRecord(ctx context.Context, userID, accountID, recordID string) error {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return err
	}

	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRecordNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}
	if existing.ReconcileReportID != nil {
		return ErrRecordReconciled
	}

	if err := c.repo.DeleteCheckingRecord(ctx, accountID, recordID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRecordNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete record.")
	}

	return nil
}
