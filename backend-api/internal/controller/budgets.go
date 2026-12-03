package controller

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

func isBudgetableAccountType(accType string) bool {
	return accType == "checking" || accType == "savings" || accType == "credit card"
}

func validateBudgetMetadata(req models.BudgetRequest) (string, string, string, float64, error) {
	name, err := validateTrimmedField(req.Name, 100, "MISSING_NAME", "INVALID_NAME", "Budget name")
	if err != nil {
		return "", "", "", 0, err
	}
	desc := strings.TrimSpace(req.Description)
	if len([]rune(desc)) > 255 {
		return "", "", "", 0, NewAppError(http.StatusBadRequest, "INVALID_DESCRIPTION", "Budget description must not exceed 255 characters.")
	}
	if err := validateNoProhibitedDigits(desc, "Budget description"); err != nil {
		return "", "", "", 0, err
	}
	bType := strings.ToLower(strings.TrimSpace(req.BudgetType))
	if bType == "" {
		bType = models.BudgetTypeSpend
	}
	if bType != models.BudgetTypeSpend && bType != models.BudgetTypeLedger {
		return "", "", "", 0, NewAppError(http.StatusBadRequest, "INVALID_BUDGET_TYPE", "budget_type must be 'spend' or 'ledger'.")
	}
	if math.IsNaN(req.DailySpendLimit) || math.IsInf(req.DailySpendLimit, 0) || req.DailySpendLimit <= 0 {
		return "", "", "", 0, NewAppError(http.StatusBadRequest, "INVALID_DAILY_LIMIT", "daily_spend_limit must be greater than 0.")
	}
	return name, desc, bType, req.DailySpendLimit, nil
}

func deduplicateUUIDs(rawIDs []string, label string) ([]string, error) {
	seen := make(map[string]bool, len(rawIDs))
	out := make([]string, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id := strings.TrimSpace(raw)
		if _, err := uuid.Parse(id); err != nil {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_ID", "Invalid UUID in "+label+".")
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func (c *Controller) validateBudgetAccounts(ctx context.Context, userID string, rawIDs []string) ([]string, error) {
	ids, err := deduplicateUUIDs(rawIDs, "account_ids")
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		acc, err := c.verifyAccountAccess(ctx, userID, id, models.AccessLevelRead)
		if err != nil {
			return nil, err
		}
		if !isBudgetableAccountType(acc.Type) {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Budgets only support checking, savings, and credit card accounts.")
		}
	}
	return ids, nil
}

func (c *Controller) validateBudgetExcludedCategories(ctx context.Context, userID string, rawIDs []string) ([]string, error) {
	ids, err := deduplicateUUIDs(rawIDs, "excluded_category_ids")
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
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
	}
	return ids, nil
}

func resolveBudgetStartDate(bType string, req models.BudgetRequest, existingStart *string, now time.Time) (*string, error) {
	if bType != models.BudgetTypeLedger {
		return nil, nil
	}
	if req.StartDate != nil && strings.TrimSpace(*req.StartDate) != "" {
		_, formatted, err := parseISODateStrict(*req.StartDate, "INVALID_DATE", "start_date must be formatted as YYYY-MM-DD.")
		if err != nil {
			return nil, err
		}
		return &formatted, nil
	}
	if existingStart != nil && strings.TrimSpace(*existingStart) != "" {
		s := *existingStart
		return &s, nil
	}
	if strings.TrimSpace(req.AsOfDate) != "" {
		_, formatted, err := parseISODateStrict(req.AsOfDate, "INVALID_DATE", "as_of_date must be formatted as YYYY-MM-DD.")
		if err != nil {
			return nil, err
		}
		return &formatted, nil
	}
	today := now.Format("2006-01-02")
	return &today, nil
}

func toBudgetResponse(b *models.Budget) *models.BudgetResponse {
	accIDs := b.AccountIDs
	if accIDs == nil {
		accIDs = []string{}
	}
	catIDs := b.ExcludedCategoryIDs
	if catIDs == nil {
		catIDs = []string{}
	}
	return &models.BudgetResponse{
		ID:                  b.ID,
		UserID:              b.UserID,
		Name:                b.Name,
		Description:         b.Description,
		BudgetType:          b.BudgetType,
		DailySpendLimit:     b.DailySpendLimit,
		StartDate:           b.StartDate,
		AccountIDs:          accIDs,
		ExcludedCategoryIDs: catIDs,
		CreatedAt:           b.CreatedAt,
		UpdatedAt:           b.UpdatedAt,
	}
}

// CreateBudget creates a new decoupled Budget by Spend configuration.
func (c *Controller) CreateBudget(ctx context.Context, userID string, req models.BudgetRequest) (*models.BudgetResponse, error) {
	name, desc, bType, limit, err := validateBudgetMetadata(req)
	if err != nil {
		return nil, err
	}
	accIDs, err := c.validateBudgetAccounts(ctx, userID, req.AccountIDs)
	if err != nil {
		return nil, err
	}
	catIDs, err := c.validateBudgetExcludedCategories(ctx, userID, req.ExcludedCategoryIDs)
	if err != nil {
		return nil, err
	}

	now := c.nowUTC()
	startDate, err := resolveBudgetStartDate(bType, req, nil, now)
	if err != nil {
		return nil, err
	}
	budget := &models.Budget{
		ID:                  uuid.New().String(),
		UserID:              userID,
		Name:                name,
		Description:         desc,
		BudgetType:          bType,
		DailySpendLimit:     limit,
		StartDate:           startDate,
		AccountIDs:          accIDs,
		ExcludedCategoryIDs: catIDs,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := c.repo.CreateBudget(ctx, budget); err != nil {
		trace.LogError(ctx, err, "Failed to create budget for user %s", userID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create budget.")
	}
	trace.LogInfo(ctx, "Budget created: %s (%s) by user %s", budget.Name, budget.ID, userID)
	return toBudgetResponse(budget), nil
}

// ListBudgets returns all budgets owned by the authenticated user.
func (c *Controller) ListBudgets(ctx context.Context, userID string) ([]*models.BudgetResponse, error) {
	budgets, err := c.repo.ListBudgetsByUserID(ctx, userID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list budgets.")
	}
	res := make([]*models.BudgetResponse, len(budgets))
	for i, b := range budgets {
		res[i] = toBudgetResponse(b)
	}
	return res, nil
}

// GetBudget returns a single budget owned by the authenticated user.
func (c *Controller) GetBudget(ctx context.Context, userID, budgetID string) (*models.BudgetResponse, error) {
	b, err := c.repo.GetBudgetByID(ctx, userID, budgetID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve budget.")
	}
	return toBudgetResponse(b), nil
}

// UpdateBudget updates a budget's metadata, daily spend limit, linked accounts, and excluded categories.
func (c *Controller) UpdateBudget(ctx context.Context, userID, budgetID string, req models.BudgetRequest) (*models.BudgetResponse, error) {
	existing, err := c.repo.GetBudgetByID(ctx, userID, budgetID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve budget.")
	}
	name, desc, bType, limit, err := validateBudgetMetadata(req)
	if err != nil {
		return nil, err
	}
	accIDs, err := c.validateBudgetAccounts(ctx, userID, req.AccountIDs)
	if err != nil {
		return nil, err
	}
	catIDs, err := c.validateBudgetExcludedCategories(ctx, userID, req.ExcludedCategoryIDs)
	if err != nil {
		return nil, err
	}

	now := c.nowUTC()
	startDate, err := resolveBudgetStartDate(bType, req, existing.StartDate, now)
	if err != nil {
		return nil, err
	}
	updated := &models.Budget{
		ID:                  existing.ID,
		UserID:              existing.UserID,
		Name:                name,
		Description:         desc,
		BudgetType:          bType,
		DailySpendLimit:     limit,
		StartDate:           startDate,
		AccountIDs:          accIDs,
		ExcludedCategoryIDs: catIDs,
		CreatedAt:           existing.CreatedAt,
		UpdatedAt:           now,
	}
	if err := c.repo.UpdateBudget(ctx, updated); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update budget.")
	}
	trace.LogInfo(ctx, "Budget updated: %s (%s) by user %s", updated.Name, updated.ID, userID)
	return toBudgetResponse(updated), nil
}

// DeleteBudget permanently deletes a budget owned by the authenticated user.
func (c *Controller) DeleteBudget(ctx context.Context, userID, budgetID string) error {
	if err := c.repo.DeleteBudget(ctx, userID, budgetID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete budget.")
	}
	trace.LogInfo(ctx, "Budget deleted: %s by user %s", budgetID, userID)
	return nil
}
