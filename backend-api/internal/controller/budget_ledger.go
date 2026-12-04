package controller

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

func toBudgetLedgerEntryResponse(e *models.BudgetLedgerEntry) *models.BudgetLedgerEntryResponse {
	return &models.BudgetLedgerEntryResponse{
		ID:              e.ID,
		BudgetID:        e.BudgetID,
		SourceAccountID: e.SourceAccountID,
		CategoryID:      e.CategoryID,
		Amount:          e.Amount,
		EntryDate:       e.EntryDate,
		Entity:          e.Entity,
		Description:     e.Description,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func (c *Controller) requireLedgerBudget(ctx context.Context, userID, budgetID string) (*models.Budget, error) {
	b, err := c.repo.GetBudgetByID(ctx, userID, budgetID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve budget.")
	}
	if b.BudgetType != models.BudgetTypeLedger {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_BUDGET_TYPE", "Ledger entries are only supported on 'ledger' budgets.")
	}
	return b, nil
}

func (c *Controller) validateOptionalLedgerAccount(ctx context.Context, userID string, raw *string) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id := strings.TrimSpace(*raw)
	if _, err := uuid.Parse(id); err != nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ID", "Invalid UUID in source_account_id.")
	}
	acc, err := c.verifyAccountAccess(ctx, userID, id, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	if !isBudgetableAccountType(acc.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Budgets only support checking, savings, and credit card accounts.")
	}
	return &id, nil
}

func (c *Controller) validateOptionalLedgerCategory(ctx context.Context, userID string, budget *models.Budget, raw *string) (*string, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id := strings.TrimSpace(*raw)
	if _, err := uuid.Parse(id); err != nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ID", "Invalid UUID in category_id.")
	}
	for _, exID := range budget.ExcludedCategoryIDs {
		if exID == id {
			return nil, NewAppError(http.StatusBadRequest, "EXCLUDED_CATEGORY", "Excluded categories cannot be added to this budget ledger.")
		}
	}
	cat, err := c.repo.GetCategoryByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to validate category.")
	}
	if cat.UserID != nil && *cat.UserID != userID {
		return nil, NewAppError(http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
	}
	return &id, nil
}

func validateLedgerEntryFields(req models.BudgetLedgerEntryRequest) (float64, string, string, string, error) {
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount == 0 {
		return 0, "", "", "", NewAppError(http.StatusBadRequest, "INVALID_AMOUNT", "amount must be a non-zero number.")
	}
	_, entryDate, err := parseISODateStrict(req.EntryDate, "INVALID_DATE", "entry_date must be formatted as YYYY-MM-DD.")
	if err != nil {
		return 0, "", "", "", err
	}
	entity := strings.TrimSpace(req.Entity)
	if len([]rune(entity)) > 255 {
		return 0, "", "", "", NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "Entity must not exceed 255 characters.")
	}
	desc := strings.TrimSpace(req.Description)
	if len([]rune(desc)) > 255 {
		return 0, "", "", "", NewAppError(http.StatusBadRequest, "INVALID_DESCRIPTION", "Description must not exceed 255 characters.")
	}
	return req.Amount, entryDate, entity, desc, nil
}

// CreateBudgetLedgerEntry adds an independent mutable entry to a Budget by Ledger.
func (c *Controller) CreateBudgetLedgerEntry(ctx context.Context, userID, budgetID string, req models.BudgetLedgerEntryRequest) (*models.BudgetLedgerEntryResponse, error) {
	budget, err := c.requireLedgerBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	amount, entryDate, entity, desc, err := validateLedgerEntryFields(req)
	if err != nil {
		return nil, err
	}
	srcAccID, err := c.validateOptionalLedgerAccount(ctx, userID, req.SourceAccountID)
	if err != nil {
		return nil, err
	}
	catID, err := c.validateOptionalLedgerCategory(ctx, userID, budget, req.CategoryID)
	if err != nil {
		return nil, err
	}

	now := c.nowUTC()
	entry := &models.BudgetLedgerEntry{
		ID:              uuid.New().String(),
		BudgetID:        budgetID,
		SourceAccountID: srcAccID,
		CategoryID:      catID,
		Amount:          amount,
		EntryDate:       entryDate,
		Entity:          entity,
		Description:     desc,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := c.repo.CreateBudgetLedgerEntry(ctx, entry); err != nil {
		trace.LogError(ctx, err, "Failed to create ledger entry for budget %s", budgetID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create budget ledger entry.")
	}
	return toBudgetLedgerEntryResponse(entry), nil
}

// ListBudgetLedgerEntries returns all entries for a Budget by Ledger ordered newest-first.
func (c *Controller) ListBudgetLedgerEntries(ctx context.Context, userID, budgetID string) ([]*models.BudgetLedgerEntryResponse, error) {
	if _, err := c.requireLedgerBudget(ctx, userID, budgetID); err != nil {
		return nil, err
	}
	entries, err := c.repo.ListBudgetLedgerEntries(ctx, budgetID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list budget ledger entries.")
	}
	res := make([]*models.BudgetLedgerEntryResponse, len(entries))
	for i, e := range entries {
		res[i] = toBudgetLedgerEntryResponse(e)
	}
	return res, nil
}

// UpdateBudgetLedgerEntry updates an existing mutable entry inside a Budget by Ledger.
func (c *Controller) UpdateBudgetLedgerEntry(ctx context.Context, userID, budgetID, entryID string, req models.BudgetLedgerEntryRequest) (*models.BudgetLedgerEntryResponse, error) {
	budget, err := c.requireLedgerBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	existing, err := c.repo.GetBudgetLedgerEntryByID(ctx, budgetID, entryID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "ENTRY_NOT_FOUND", "Budget ledger entry not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve budget ledger entry.")
	}
	amount, entryDate, entity, desc, err := validateLedgerEntryFields(req)
	if err != nil {
		return nil, err
	}
	srcAccID, err := c.validateOptionalLedgerAccount(ctx, userID, req.SourceAccountID)
	if err != nil {
		return nil, err
	}
	catID, err := c.validateOptionalLedgerCategory(ctx, userID, budget, req.CategoryID)
	if err != nil {
		return nil, err
	}

	updated := &models.BudgetLedgerEntry{
		ID:              existing.ID,
		BudgetID:        existing.BudgetID,
		SourceAccountID: srcAccID,
		CategoryID:      catID,
		Amount:          amount,
		EntryDate:       entryDate,
		Entity:          entity,
		Description:     desc,
		CreatedAt:       existing.CreatedAt,
		UpdatedAt:       c.nowUTC(),
	}
	if err := c.repo.UpdateBudgetLedgerEntry(ctx, updated); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update budget ledger entry.")
	}
	return toBudgetLedgerEntryResponse(updated), nil
}

// DeleteBudgetLedgerEntry permanently deletes an entry from a Budget by Ledger.
func (c *Controller) DeleteBudgetLedgerEntry(ctx context.Context, userID, budgetID, entryID string) error {
	if _, err := c.requireLedgerBudget(ctx, userID, budgetID); err != nil {
		return err
	}
	if err := c.repo.DeleteBudgetLedgerEntry(ctx, budgetID, entryID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "ENTRY_NOT_FOUND", "Budget ledger entry not found.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete budget ledger entry.")
	}
	return nil
}
