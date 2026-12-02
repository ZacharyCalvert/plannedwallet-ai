package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

// LinkBudgetAccount links an eligible transactional account to a budget.
func (c *Controller) LinkBudgetAccount(ctx context.Context, userID, budgetID string, req models.BudgetAccountLinkRequest) error {
	if _, err := c.verifyOwnedBudget(ctx, userID, budgetID); err != nil {
		return err
	}
	if _, err := c.verifyBudgetAccountEligible(ctx, userID, req.AccountID); err != nil {
		return err
	}
	link := &models.BudgetAccount{ID: uuid.New().String(), BudgetID: budgetID, AccountID: strings.TrimSpace(req.AccountID), CreatedAt: c.nowUTC()}
	if err := c.repo.AddBudgetAccount(ctx, link); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return ErrBudgetLinkConflict
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link account to budget.")
	}
	return nil
}

// UnlinkBudgetAccount removes an account link from a budget.
func (c *Controller) UnlinkBudgetAccount(ctx context.Context, userID, budgetID, accountID string) error {
	if _, err := c.verifyOwnedBudget(ctx, userID, budgetID); err != nil {
		return err
	}
	if err := c.repo.RemoveBudgetAccount(ctx, budgetID, accountID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrBudgetLinkNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink account from budget.")
	}
	return nil
}

func (c *Controller) loadValidatedRecurringForBudget(ctx context.Context, userID, rawID string) (*models.RecurringTransaction, error) {
	rtID := strings.TrimSpace(rawID)
	if err := validateUUID(rtID, "recurring_transaction_id"); err != nil {
		return nil, err
	}
	rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, rtID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecurringTransactionNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify recurring transaction.")
	}
	return rt, nil
}

// LinkBudgetRecurringTransaction links a recurring bill/income to a budget and records a history transition.
func (c *Controller) LinkBudgetRecurringTransaction(ctx context.Context, userID, budgetID string, req models.BudgetRecurringLinkRequest) error {
	b, err := c.verifyOwnedBudget(ctx, userID, budgetID)
	if err != nil {
		return err
	}
	rt, err := c.loadValidatedRecurringForBudget(ctx, userID, req.RecurringTransactionID)
	if err != nil {
		return err
	}
	existingTxs, err := c.loadLinkedBudgetRecurringTxs(ctx, userID, budgetID)
	if err != nil {
		return err
	}
	customDaily := b.CustomDailySpend
	if req.CustomDailySpend != nil {
		customDaily = req.CustomDailySpend
	}
	dailyIncome, dailyBills := computeBudgetRates(append(existingTxs, rt))
	dailyLimit, err := resolveEffectiveDailyLimit(dailyIncome, dailyBills, customDaily)
	if err != nil {
		return err
	}
	link := &models.BudgetRecurringTransaction{ID: uuid.New().String(), BudgetID: budgetID, RecurringTransactionID: rt.ID, CreatedAt: c.nowUTC()}
	if err := c.repo.AddBudgetRecurringTransaction(ctx, link); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return ErrBudgetLinkConflict
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link recurring transaction to budget.")
	}
	if req.CustomDailySpend != nil {
		b.CustomDailySpend, b.UpdatedAt = req.CustomDailySpend, c.nowUTC()
		if err := c.repo.UpdateBudget(ctx, b); err != nil {
			return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update budget daily spend limit.")
		}
	}
	return c.recordBudgetHistoryChange(ctx, budgetID, dailyIncome, dailyBills, dailyLimit, req.AsOfDate)
}

// UnlinkBudgetRecurringTransaction unlinks a recurring bill/income from a budget and updates budget history.
func (c *Controller) UnlinkBudgetRecurringTransaction(ctx context.Context, userID, budgetID, recurringID string, customDaily *float64, asOfDate ...string) error {
	b, err := c.verifyOwnedBudget(ctx, userID, budgetID)
	if err != nil {
		return err
	}
	existingTxs, err := c.loadLinkedBudgetRecurringTxs(ctx, userID, budgetID)
	if err != nil {
		return err
	}
	remaining := filterOutRecurring(existingTxs, recurringID)
	effectiveCustom := b.CustomDailySpend
	if customDaily != nil {
		effectiveCustom = customDaily
	}
	dailyIncome, dailyBills := computeBudgetRates(remaining)
	dailyLimit, err := resolveEffectiveDailyLimit(dailyIncome, dailyBills, effectiveCustom)
	if err != nil {
		return err
	}
	if err := c.repo.RemoveBudgetRecurringTransaction(ctx, budgetID, recurringID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrBudgetLinkNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink recurring transaction from budget.")
	}
	if customDaily != nil {
		b.CustomDailySpend, b.UpdatedAt = customDaily, c.nowUTC()
		if err := c.repo.UpdateBudget(ctx, b); err != nil {
			return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update budget daily spend limit.")
		}
	}
	return c.recordBudgetHistoryChange(ctx, budgetID, dailyIncome, dailyBills, dailyLimit, asOfDate...)
}

func filterOutRecurring(txs []*models.RecurringTransaction, removeID string) []*models.RecurringTransaction {
	out := make([]*models.RecurringTransaction, 0, len(txs))
	for _, rt := range txs {
		if rt.ID != removeID {
			out = append(out, rt)
		}
	}
	return out
}

func (c *Controller) syncBudgetsByIDs(ctx context.Context, userID string, budgetIDs []string) {
	for _, budgetID := range budgetIDs {
		b, err := c.repo.GetBudgetByID(ctx, budgetID)
		if err != nil || b.UserID != userID {
			continue
		}
		txs, err := c.loadLinkedBudgetRecurringTxs(ctx, userID, budgetID)
		if err != nil {
			trace.LogError(ctx, err, "Failed to load linked recurring transactions during budget sync: %s", budgetID)
			continue
		}
		dailyIncome, dailyBills := computeBudgetRates(txs)
		dailyLimit, err := resolveEffectiveDailyLimit(dailyIncome, dailyBills, b.CustomDailySpend)
		if err != nil {
			history, histErr := c.repo.ListBudgetHistory(ctx, budgetID)
			if histErr != nil {
				trace.LogError(ctx, histErr, "Failed to load budget history during budget sync: %s", budgetID)
			} else if len(history) > 0 {
				dailyLimit = history[len(history)-1].DailySpendLimit
			}
			// Persist fallback explicit daily limit so auto-mode budgets do not remain inconsistent when bills >= income.
			if dailyLimit > 0 {
				fallback := dailyLimit
				b.CustomDailySpend, b.UpdatedAt = &fallback, c.nowUTC()
				if updErr := c.repo.UpdateBudget(ctx, b); updErr != nil {
					trace.LogError(ctx, updErr, "Failed to persist fallback custom_daily_spend during budget sync: %s", budgetID)
				}
			}
		}
		if histErr := c.recordBudgetHistoryChange(ctx, budgetID, dailyIncome, dailyBills, dailyLimit); histErr != nil {
			trace.LogError(ctx, histErr, "Failed to record budget history during sync: %s", budgetID)
		}
	}
}

func (c *Controller) syncBudgetsForRecurringChange(ctx context.Context, userID, recurringID string) {
	ids, err := c.repo.ListBudgetIDsByRecurringTransactionID(ctx, recurringID)
	if err != nil || len(ids) == 0 {
		return
	}
	c.syncBudgetsByIDs(ctx, userID, ids)
}
