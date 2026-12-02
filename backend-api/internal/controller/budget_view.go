package controller

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

func (c *Controller) collectBudgetAccountRecords(ctx context.Context, userID string, accIDs []string, startDate, endDate string) ([]models.AccountResponse, []*models.CheckingRecord, error) {
	var accounts []models.AccountResponse
	var allRecords []*models.CheckingRecord
	// Fetch ±transferMatchWindowDays around [startDate, endDate] so internal transfers spanning either boundary still pair cleanly.
	fetchStart, fetchEnd := startDate, endDate
	if t, err := time.Parse("2006-01-02", startDate); err == nil {
		fetchStart = t.AddDate(0, 0, -transferMatchWindowDays).Format("2006-01-02")
	}
	if t, err := time.Parse("2006-01-02", endDate); err == nil {
		fetchEnd = t.AddDate(0, 0, transferMatchWindowDays).Format("2006-01-02")
	}
	for _, accID := range accIDs {
		acc, err := c.verifyAccountAccess(ctx, userID, accID, models.AccessLevelRead)
		if err != nil || !isRecordSupportedAccount(acc.Type) {
			continue
		}
		accounts = append(accounts, models.AccountResponse{
			ID: acc.ID, Name: acc.Name, Type: acc.Type, Description: acc.Description,
			AdminID: acc.AdminID, CreatedAt: acc.CreatedAt, UpdatedAt: acc.UpdatedAt,
		})
		recs, err := c.repo.ListCheckingRecords(ctx, acc.ID, nil, &fetchStart, &fetchEnd)
		if err != nil {
			return nil, nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget account records.")
		}
		allRecords = append(allRecords, recs...)
	}
	if accounts == nil {
		accounts = []models.AccountResponse{}
	}
	return accounts, allRecords, nil
}

func aggregateDailyBudgetSpend(
	records []*models.CheckingRecord,
	startDate, endDate string,
	txs []*models.RecurringTransaction,
) map[string]float64 {
	linkedBills := make(map[string]*models.RecurringTransaction)
	linkedIncomeIDs := make(map[string]bool)
	for _, rt := range txs {
		if rt.Amount < 0 {
			linkedBills[rt.ID] = rt
		} else if rt.Amount > 0 {
			linkedIncomeIDs[rt.ID] = true
		}
	}
	transferIDs := detectInternalTransferIDs(records)
	dailySpend := make(map[string]float64)
	for _, rec := range records {
		if rec.DateSent < startDate || rec.DateSent > endDate {
			continue
		}
		spend := computeRecordBudgetSpend(rec, linkedBills, linkedIncomeIDs, transferIDs)
		if spend != 0 {
			dailySpend[rec.DateSent] += spend
		}
	}
	return dailySpend
}

func resolveBudgetViewEndDate(startDate string, asOfDate []string, now time.Time) (string, error) {
	endDate := now.Format("2006-01-02")
	if len(asOfDate) > 0 {
		if trimmed := strings.TrimSpace(asOfDate[0]); trimmed != "" {
			if err := validateRequiredISODate(trimmed, "INVALID_DATE", "as_of_date is required.", "INVALID_DATE", "as_of_date must be formatted as YYYY-MM-DD."); err != nil {
				return "", err
			}
			endDate = trimmed
		}
	}
	if startDate > endDate {
		endDate = startDate
	}
	return endDate, nil
}

func assembleBudgetViewResponse(
	summary models.BudgetResponse,
	accounts []models.AccountResponse,
	txs []*models.RecurringTransaction,
	historyPtrs []*models.BudgetHistoryEntry,
	points []models.BudgetDailyPoint,
	totals budgetSummaryTotals,
	now time.Time,
) *models.BudgetViewResponse {
	recResponses := make([]models.RecurringTransactionResponse, 0, len(txs))
	for _, rt := range txs {
		recResponses = append(recResponses, toRecurringTransactionResponse(rt, now))
	}
	histValues := make([]models.BudgetHistoryEntry, 0, len(historyPtrs))
	for _, h := range historyPtrs {
		histValues = append(histValues, *h)
	}
	return &models.BudgetViewResponse{
		Budget:                summary,
		Accounts:              accounts,
		RecurringTransactions: recResponses,
		History:               histValues,
		DailyPoints:           points,
		TotalDays:             totals.TotalDays,
		DaysUnderDaily:        totals.DaysUnderDaily,
		DaysFailedDaily:       totals.DaysFailedDaily,
		DaysUnderCumulative:   totals.DaysUnderCumulative,
		DaysFailedCumulative:  totals.DaysFailedCumulative,
		TotalVariance:         totals.TotalVariance,
		TotalNetSavings:       totals.TotalNetSavings,
	}
}

func (c *Controller) loadBudgetViewInputs(ctx context.Context, userID, budgetID string) (*models.Budget, models.BudgetResponse, []*models.BudgetHistoryEntry, []*models.RecurringTransaction, error) {
	b, err := c.verifyOwnedBudget(ctx, userID, budgetID)
	if err != nil {
		return nil, models.BudgetResponse{}, nil, nil, err
	}
	summary, err := c.buildBudgetResponse(ctx, userID, b)
	if err != nil {
		return nil, models.BudgetResponse{}, nil, nil, err
	}
	historyPtrs, err := c.repo.ListBudgetHistory(ctx, b.ID)
	if err != nil {
		return nil, models.BudgetResponse{}, nil, nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load budget history.")
	}
	txs, err := c.loadLinkedBudgetRecurringTxs(ctx, userID, b.ID)
	if err != nil {
		return nil, models.BudgetResponse{}, nil, nil, err
	}
	return b, summary, historyPtrs, txs, nil
}

// GetBudgetView computes the complete daily spending timeline, pass/fail counts, and variance totals for a budget.
func (c *Controller) GetBudgetView(ctx context.Context, userID, budgetID string, asOfDate ...string) (*models.BudgetViewResponse, error) {
	b, summary, historyPtrs, txs, err := c.loadBudgetViewInputs(ctx, userID, budgetID)
	if err != nil {
		return nil, err
	}
	now := c.nowUTC()
	endDate, err := resolveBudgetViewEndDate(b.StartDate, asOfDate, now)
	if err != nil {
		return nil, err
	}
	accounts, records, err := c.collectBudgetAccountRecords(ctx, userID, summary.AccountIDs, b.StartDate, endDate)
	if err != nil {
		return nil, err
	}
	dailySpend := aggregateDailyBudgetSpend(records, b.StartDate, endDate, txs)
	points, totals := buildBudgetDailySeries(b.StartDate, endDate, historyPtrs, dailySpend)
	return assembleBudgetViewResponse(summary, accounts, txs, historyPtrs, points, totals, now), nil
}
