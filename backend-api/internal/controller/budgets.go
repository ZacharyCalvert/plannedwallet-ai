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
	ErrBudgetNotFound        = NewAppError(http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
	ErrBudgetExceedsIncome   = NewAppError(http.StatusBadRequest, "BUDGET_EXCEEDS_INCOME", "Bills exceed or equal income. Provide a positive custom_daily_spend or adjust linked bills/income.")
	ErrInvalidBudgetLimit    = NewAppError(http.StatusBadRequest, "INVALID_DAILY_SPEND", "custom_daily_spend must be a finite positive number.")
	ErrInvalidBudgetAccount  = NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Budgets only support checking, savings, and credit card accounts.")
	ErrBudgetLinkConflict    = NewAppError(http.StatusConflict, "ALREADY_LINKED", "Item is already linked to this budget.")
	ErrBudgetLinkNotFound    = NewAppError(http.StatusNotFound, "LINK_NOT_FOUND", "Linked item was not found on this budget.")
)

func validateBudgetNameAndDesc(rawName, rawDesc string) (string, string, error) {
	name := strings.TrimSpace(rawName)
	desc := strings.TrimSpace(rawDesc)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_BUDGET_NAME", "Budget name must be 1 to 100 characters.")
	}
	if utf8.RuneCountInString(desc) > 255 {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_BUDGET_DESCRIPTION", "Budget description must be 255 characters or fewer.")
	}
	return name, desc, nil
}

func resolveEffectiveDailyLimit(dailyIncome, dailyBills float64, customDaily *float64) (float64, error) {
	if customDaily != nil {
		if math.IsNaN(*customDaily) || math.IsInf(*customDaily, 0) || *customDaily <= 0 {
			return 0, ErrInvalidBudgetLimit
		}
		return roundCents(*customDaily), nil
	}
	if dailyIncome <= dailyBills {
		return 0, ErrBudgetExceedsIncome
	}
	return roundCents(dailyIncome - dailyBills), nil
}

func (c *Controller) verifyOwnedBudget(ctx context.Context, userID, budgetID string) (*models.Budget, error) {
	b, err := c.repo.GetBudgetByID(ctx, budgetID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrBudgetNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve budget.")
	}
	if b.UserID != userID {
		return nil, ErrBudgetNotFound
	}
	return b, nil
}

func (c *Controller) verifyBudgetAccountEligible(ctx context.Context, userID, accountID string) (*models.Account, error) {
	if err := validateUUID(accountID, "account_id"); err != nil {
		return nil, err
	}
	acc, err := c.verifyAccountAccess(ctx, userID, accountID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	if !isRecordSupportedAccount(acc.Type) {
		return nil, ErrInvalidBudgetAccount
	}
	return acc, nil
}

func (c *Controller) resolveBudgetRecurringList(ctx context.Context, userID string, ids []string) ([]*models.RecurringTransaction, error) {
	seen := make(map[string]bool, len(ids))
	out := make([]*models.RecurringTransaction, 0, len(ids))
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] {
			continue
		}
		if err := validateUUID(id, "recurring_transaction_id"); err != nil {
			return nil, err
		}
		rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrRecurringTransactionNotFound
			}
			return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify recurring transaction.")
		}
		seen[id] = true
		out = append(out, rt)
	}
	return out, nil
}

func (c *Controller) resolveBudgetAccountIDs(ctx context.Context, userID string, ids []string) ([]string, error) {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] {
			continue
		}
		if _, err := c.verifyBudgetAccountEligible(ctx, userID, id); err != nil {
			return nil, err
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

func (c *Controller) buildBudgetResponse(ctx context.Context, userID string, b *models.Budget) (models.BudgetResponse, error) {
	accIDs, err := c.repo.ListBudgetAccountIDs(ctx, b.ID)
	if err != nil {
		return models.BudgetResponse{}, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget accounts.")
	}
	recIDs, err := c.repo.ListBudgetRecurringTransactionIDs(ctx, b.ID)
	if err != nil {
		return models.BudgetResponse{}, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget recurring transactions.")
	}
	history, err := c.repo.ListBudgetHistory(ctx, b.ID)
	if err != nil {
		return models.BudgetResponse{}, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget history.")
	}
	var dailyIncome, dailyBills, dailyLimit float64
	if len(history) > 0 {
		latest := history[len(history)-1]
		dailyIncome, dailyBills, dailyLimit = latest.DailyIncome, latest.DailyBills, latest.DailySpendLimit
	}
	return models.BudgetResponse{
		ID: b.ID, UserID: b.UserID, Name: b.Name, Description: b.Description,
		StartDate: b.StartDate, CustomDailySpend: b.CustomDailySpend,
		DailyIncome: dailyIncome, DailyBills: dailyBills, DailySpendLimit: dailyLimit,
		AccountIDs: nonNilStrings(accIDs), RecurringTransactionIDs: nonNilStrings(recIDs),
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
	}, nil
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func (c *Controller) attachBudgetInitialLinks(ctx context.Context, budgetID string, accIDs []string, txs []*models.RecurringTransaction, now time.Time) error {
	for _, accID := range accIDs {
		link := &models.BudgetAccount{ID: uuid.New().String(), BudgetID: budgetID, AccountID: accID, CreatedAt: now}
		if err := c.repo.AddBudgetAccount(ctx, link); err != nil {
			return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link account to budget.")
		}
	}
	for _, rt := range txs {
		link := &models.BudgetRecurringTransaction{ID: uuid.New().String(), BudgetID: budgetID, RecurringTransactionID: rt.ID, CreatedAt: now}
		if err := c.repo.AddBudgetRecurringTransaction(ctx, link); err != nil {
			return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link recurring transaction to budget.")
		}
	}
	return nil
}

func resolveOptionalEffectiveDate(raw string, now time.Time) (string, time.Time, error) {
	if trimmed := strings.TrimSpace(raw); trimmed != "" {
		if err := validateRequiredISODate(trimmed, "INVALID_DATE", "as_of_date is required.", "INVALID_DATE", "as_of_date must be formatted as YYYY-MM-DD."); err != nil {
			return "", time.Time{}, err
		}
		parsed, _ := time.Parse("2006-01-02", trimmed)
		return trimmed, parsed, nil
	}
	return now.Format("2006-01-02"), now, nil
}

// CreateBudget creates a new budget with its initial history entry and optional account/recurring links.
func (c *Controller) CreateBudget(ctx context.Context, userID string, req models.BudgetCreateRequest) (*models.BudgetResponse, error) {
	name, desc, err := validateBudgetNameAndDesc(req.Name, req.Description)
	if err != nil {
		return nil, err
	}
	now := c.nowUTC()
	startDate, _, err := resolveOptionalEffectiveDate(req.StartDate, now)
	if err != nil {
		return nil, err
	}
	accIDs, err := c.resolveBudgetAccountIDs(ctx, userID, req.AccountIDs)
	if err != nil {
		return nil, err
	}
	txs, err := c.resolveBudgetRecurringList(ctx, userID, req.RecurringTransactionIDs)
	if err != nil {
		return nil, err
	}
	dailyIncome, dailyBills := computeBudgetRates(txs)
	dailyLimit, err := resolveEffectiveDailyLimit(dailyIncome, dailyBills, req.CustomDailySpend)
	if err != nil {
		return nil, err
	}
	budget := &models.Budget{
		ID: uuid.New().String(), UserID: userID, Name: name, Description: desc,
		StartDate: startDate, CustomDailySpend: req.CustomDailySpend, CreatedAt: now, UpdatedAt: now,
	}
	if err := c.persistBudgetWithLinks(ctx, budget, accIDs, txs, dailyIncome, dailyBills, dailyLimit, now); err != nil {
		return nil, err
	}
	trace.LogInfo(ctx, "Created budget %s for user %s (limit=%.2f)", budget.ID, userID, dailyLimit)
	res, err := c.buildBudgetResponse(ctx, userID, budget)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Controller) persistBudgetWithLinks(
	ctx context.Context,
	budget *models.Budget,
	accIDs []string,
	txs []*models.RecurringTransaction,
	dailyIncome, dailyBills, dailyLimit float64,
	now time.Time,
) error {
	initHist := &models.BudgetHistoryEntry{
		ID: uuid.New().String(), BudgetID: budget.ID, StartDate: budget.StartDate, EndDate: nil,
		DailyIncome: dailyIncome, DailyBills: dailyBills, DailySpendLimit: dailyLimit, CreatedAt: now,
	}
	if err := c.repo.CreateBudget(ctx, budget, initHist); err != nil {
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create budget.")
	}
	if err := c.attachBudgetInitialLinks(ctx, budget.ID, accIDs, txs, now); err != nil {
		_ = c.repo.DeleteBudget(ctx, budget.ID)
		return err
	}
	return nil
}

// ListBudgets returns all budgets owned by userID.
func (c *Controller) ListBudgets(ctx context.Context, userID string) ([]models.BudgetResponse, error) {
	items, err := c.repo.ListBudgetsByUserID(ctx, userID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list budgets.")
	}
	out := make([]models.BudgetResponse, 0, len(items))
	for _, b := range items {
		res, err := c.buildBudgetResponse(ctx, userID, b)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}

// GetBudget returns a single budget owned by userID.
func (c *Controller) GetBudget(ctx context.Context, userID, budgetID string) (*models.BudgetResponse, error) {
	b, err := c.verifyOwnedBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	res, err := c.buildBudgetResponse(ctx, userID, b)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Controller) loadLinkedBudgetRecurringTxs(ctx context.Context, userID, budgetID string) ([]*models.RecurringTransaction, error) {
	ids, err := c.repo.ListBudgetRecurringTransactionIDs(ctx, budgetID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load linked recurring transactions.")
	}
	out := make([]*models.RecurringTransaction, 0, len(ids))
	for _, id := range ids {
		rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, id)
		if err == nil && rt != nil {
			out = append(out, rt)
		}
	}
	return out, nil
}

func historyRatesUnchanged(latest *models.BudgetHistoryEntry, dailyIncome, dailyBills, dailyLimit float64) bool {
	return math.Abs(latest.DailyIncome-dailyIncome) < 0.005 &&
		math.Abs(latest.DailyBills-dailyBills) < 0.005 &&
		math.Abs(latest.DailySpendLimit-dailyLimit) < 0.005
}

func (c *Controller) recordBudgetHistoryChange(ctx context.Context, budgetID string, dailyIncome, dailyBills, dailyLimit float64, asOfDate ...string) error {
	now := c.nowUTC()
	var requested string
	if len(asOfDate) > 0 {
		requested = asOfDate[0]
	}
	today, refT, err := resolveOptionalEffectiveDate(requested, now)
	if err != nil {
		return err
	}
	history, err := c.repo.ListBudgetHistory(ctx, budgetID)
	if err != nil {
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget history.")
	}
	if len(history) > 0 {
		latest := history[len(history)-1]
		if historyRatesUnchanged(latest, dailyIncome, dailyBills, dailyLimit) {
			return nil
		}
		if latest.StartDate >= today {
			latest.EndDate = nil
			latest.DailyIncome, latest.DailyBills, latest.DailySpendLimit = dailyIncome, dailyBills, dailyLimit
			return c.repo.UpdateBudgetHistoryEntry(ctx, latest)
		}
		yesterday := refT.AddDate(0, 0, -1).Format("2006-01-02")
		latest.EndDate = &yesterday
		if err := c.repo.UpdateBudgetHistoryEntry(ctx, latest); err != nil {
			return err
		}
	}
	return c.repo.CreateBudgetHistoryEntry(ctx, &models.BudgetHistoryEntry{
		ID: uuid.New().String(), BudgetID: budgetID, StartDate: today, EndDate: nil,
		DailyIncome: dailyIncome, DailyBills: dailyBills, DailySpendLimit: dailyLimit, CreatedAt: now,
	})
}

// UpdateBudget updates budget metadata and optional explicit daily spend limit, recording history on rate changes.
func (c *Controller) UpdateBudget(ctx context.Context, userID, budgetID string, req models.BudgetUpdateRequest) (*models.BudgetResponse, error) {
	b, err := c.verifyOwnedBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	name, desc, err := validateBudgetNameAndDesc(req.Name, req.Description)
	if err != nil {
		return nil, err
	}
	txs, err := c.loadLinkedBudgetRecurringTxs(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	dailyIncome, dailyBills := computeBudgetRates(txs)
	dailyLimit, err := resolveEffectiveDailyLimit(dailyIncome, dailyBills, req.CustomDailySpend)
	if err != nil {
		return nil, err
	}
	b.Name, b.Description, b.CustomDailySpend, b.UpdatedAt = name, desc, req.CustomDailySpend, c.nowUTC()
	if err := c.repo.UpdateBudget(ctx, b); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update budget.")
	}
	if err := c.recordBudgetHistoryChange(ctx, b.ID, dailyIncome, dailyBills, dailyLimit, req.AsOfDate); err != nil {
		return nil, err
	}
	res, err := c.buildBudgetResponse(ctx, userID, b)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// DeleteBudget permanently removes a budget and its history.
func (c *Controller) DeleteBudget(ctx context.Context, userID, budgetID string) error {
	if _, err := c.verifyOwnedBudget(ctx, userID, budgetID); err != nil {
		return err
	}
	if err := c.repo.DeleteBudget(ctx, budgetID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrBudgetNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete budget.")
	}
	trace.LogInfo(ctx, "Deleted budget %s for user %s", budgetID, userID)
	return nil
}
