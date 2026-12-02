package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

// ErrRecurringTransactionNotFound is returned when a recurring transaction does not exist or belongs to another user.
var ErrRecurringTransactionNotFound = NewAppError(http.StatusNotFound, "RECURRING_TRANSACTION_NOT_FOUND", "Recurring transaction not found.")

func parseOptionalDateStr(raw *string, code, msg string) (*string, error) {
	return validateOptionalISODate(raw, code, msg)
}

func (c *Controller) verifyWritableRecordAccount(ctx context.Context, userID, accountID string) (*models.Account, error) {
	acc, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify account.")
	}
	if !c.userHasAccountAccess(ctx, acc, userID) {
		return nil, ErrAccountNotFound
	}
	if acc.AdminID != userID {
		access, err := c.repo.GetAccountAccess(ctx, accountID, userID)
		if err != nil || access == nil || !checkAccessLevel(access.AccessLevel, models.AccessLevelEdit) {
			return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Insufficient permissions for account.")
		}
	}
	if !isRecordSupportedAccount(acc.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Recurring transactions may only link to checking, savings, or credit card accounts.")
	}
	return acc, nil
}

func (c *Controller) resolveRecurringAccountAndCategory(ctx context.Context, userID string, rawAccID, rawCatID *string) (*string, *string, error) {
	var accID *string
	if rawAccID != nil && strings.TrimSpace(*rawAccID) != "" {
		trimmed := strings.TrimSpace(*rawAccID)
		if err := validateUUID(trimmed, "account_id"); err != nil {
			return nil, nil, err
		}
		if _, err := c.verifyWritableRecordAccount(ctx, userID, trimmed); err != nil {
			return nil, nil, err
		}
		accID = &trimmed
	}

	if rawCatID != nil && strings.TrimSpace(*rawCatID) != "" && accID == nil {
		return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_RECURRING_CATEGORY", "category_id cannot be set unless account_id is linked.")
	}
	catID, err := c.resolveCategoryIDForUser(ctx, userID, rawCatID)
	if err != nil {
		return nil, nil, err
	}
	return accID, catID, nil
}

func toRecurringTransactionResponse(rt *models.RecurringTransaction, refNow time.Time) models.RecurringTransactionResponse {
	nextDue, status, daysUntil := ComputeRecurringDueInfo(rt, refNow)
	var cycleStartStr *string
	if start, _ := EarmarkCycleBounds(rt, refNow); start != nil {
		iso := start.Format("2006-01-02")
		cycleStartStr = &iso
	}
	earmarkedAmt := ComputeEarmarkAmountOnDate(rt, refNow, refNow)
	return models.RecurringTransactionResponse{
		ID:                rt.ID,
		UserID:            rt.UserID,
		AccountID:         rt.AccountID,
		TransferAccountID: rt.TransferAccountID,
		CategoryID:        rt.CategoryID,
		Amount:            rt.Amount,
		LastDateApplied:   rt.LastDateApplied,
		Frequency:         rt.Frequency,
		Interval:          rt.Interval,
		Schedule:          rt.Schedule,
		Name:              rt.Name,
		Entity:            rt.Entity,
		Description:       rt.Description,
		Reminder:          rt.Reminder,
		NotifyDays:        rt.NotifyDays,
		Earmark:           rt.Earmark,
		CycleStartDate:    cycleStartStr,
		EarmarkedAmount:   earmarkedAmt,
		NextDueDate:       nextDue,
		DueStatus:         status,
		DaysUntilDue:      daysUntil,
		CreatedAt:         rt.CreatedAt,
		UpdatedAt:         rt.UpdatedAt,
	}
}

func validateRecurringIdentity(req models.RecurringTransactionRequest) (string, string, error) {
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) >= 20 {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_NAME", "name must be under 20 characters.")
	}
	entity := strings.TrimSpace(req.Entity)
	if entity == "" {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity is required.")
	}
	if req.Amount == nil || *req.Amount == 0 {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_AMOUNT", "amount must be non-zero.")
	}
	return name, entity, nil
}

func validateRecurringTiming(req models.RecurringTransactionRequest) (*string, string, int, *models.RecurringSchedule, error) {
	lastApplied, err := parseOptionalDateStr(req.LastDateApplied, "INVALID_DATE", "last_date_applied must be formatted as YYYY-MM-DD.")
	if err != nil {
		return nil, "", 0, nil, err
	}
	freq, err := normalizeRecurringFrequency(req.Frequency)
	if err != nil {
		return nil, "", 0, nil, err
	}
	interval, err := normalizeRecurringInterval(req.Interval)
	if err != nil {
		return nil, "", 0, nil, err
	}
	sched, err := normalizeAndValidateRecurringSchedule(freq, req.Schedule)
	if err != nil {
		return nil, "", 0, nil, err
	}
	return lastApplied, freq, interval, sched, nil
}

func validateRecurringNotifyDays(reminder bool, notifyDays *int) (*int, error) {
	if notifyDays == nil {
		return nil, nil
	}
	if *notifyDays < models.MinRecurringNotifyDays || *notifyDays > models.MaxRecurringNotifyDays {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_NOTIFY_DAYS", "notify_days must be between 1 and 90 days.")
	}
	if !reminder {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_NOTIFY_DAYS", "notify_days cannot be set when reminder is false.")
	}
	val := *notifyDays
	return &val, nil
}

func validateRecurringEarmark(amount float64, raw *bool) (bool, error) {
	if raw == nil || !*raw {
		return false, nil
	}
	if amount > 0 {
		return false, NewAppError(http.StatusBadRequest, "INVALID_EARMARK", "earmark is only supported on bills (negative amount).")
	}
	return true, nil
}

func validateRecurringFlags(req models.RecurringTransactionRequest) (bool, *int, bool, error) {
	reminder := req.Reminder != nil && *req.Reminder
	notifyDays, err := validateRecurringNotifyDays(reminder, req.NotifyDays)
	if err != nil {
		return false, nil, false, err
	}
	earmark, err := validateRecurringEarmark(*req.Amount, req.Earmark)
	if err != nil {
		return false, nil, false, err
	}
	return reminder, notifyDays, earmark, nil
}

func (c *Controller) validateAndBuildRecurring(ctx context.Context, userID, id string, req models.RecurringTransactionRequest, createdAt time.Time, existingTransferAccID *string) (*models.RecurringTransaction, error) {
	name, entity, err := validateRecurringIdentity(req)
	if err != nil {
		return nil, err
	}
	lastApplied, freq, interval, sched, err := validateRecurringTiming(req)
	if err != nil {
		return nil, err
	}
	reminder, notifyDays, earmark, err := validateRecurringFlags(req)
	if err != nil {
		return nil, err
	}
	accID, catID, err := c.resolveRecurringAccountAndCategory(ctx, userID, req.AccountID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	transferAccID, err := c.resolveRecurringTransferAccount(ctx, userID, *req.Amount, accID, req.TransferAccountID, existingTransferAccID)
	if err != nil {
		return nil, err
	}
	return &models.RecurringTransaction{
		ID: id, UserID: userID, AccountID: accID, TransferAccountID: transferAccID, CategoryID: catID,
		Amount: *req.Amount, LastDateApplied: lastApplied, Frequency: freq,
		Interval: interval, Schedule: sched, Name: name, Entity: entity,
		Description: strings.TrimSpace(req.Description),
		Reminder:    reminder, NotifyDays: notifyDays, Earmark: earmark,
		CreatedAt: createdAt, UpdatedAt: c.nowUTC(),
	}, nil
}

// CreateRecurringTransaction creates a new recurring transaction owned by userID.
func (c *Controller) CreateRecurringTransaction(ctx context.Context, userID string, req models.RecurringTransactionRequest) (*models.RecurringTransactionResponse, error) {
	now := c.nowUTC()
	rt, err := c.validateAndBuildRecurring(ctx, userID, uuid.New().String(), req, now, nil)
	if err != nil {
		return nil, err
	}
	rt.UpdatedAt = now
	if err := c.repo.CreateRecurringTransaction(ctx, rt); err != nil {
		trace.LogError(ctx, err, "Failed to create recurring transaction for user %s", userID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create recurring transaction.")
	}
	trace.LogInfo(ctx, "Created recurring transaction %s for user %s", rt.ID, userID)
	res := toRecurringTransactionResponse(rt, now)
	return &res, nil
}

// ListRecurringTransactions lists all recurring transactions owned by userID.
func (c *Controller) ListRecurringTransactions(ctx context.Context, userID string) ([]models.RecurringTransactionResponse, error) {
	items, err := c.repo.ListRecurringTransactionsByUserID(ctx, userID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list recurring transactions.")
	}
	now := c.nowUTC()
	res := make([]models.RecurringTransactionResponse, 0, len(items))
	for _, rt := range items {
		res = append(res, toRecurringTransactionResponse(rt, now))
	}
	return res, nil
}

// ListRecurringReminders returns upcoming or overdue recurring transactions with reminder enabled.
func (c *Controller) ListRecurringReminders(ctx context.Context, userID string) ([]models.RecurringTransactionResponse, error) {
	all, err := c.ListRecurringTransactions(ctx, userID)
	if err != nil {
		return nil, err
	}
	reminders := make([]models.RecurringTransactionResponse, 0)
	for _, rt := range all {
		if rt.Reminder && (rt.DueStatus == models.RecurringStatusOverdue || rt.DueStatus == models.RecurringStatusUpcoming) {
			reminders = append(reminders, rt)
		}
	}
	return reminders, nil
}

// GetRecurringTransaction retrieves a recurring transaction owned by userID.
func (c *Controller) GetRecurringTransaction(ctx context.Context, userID, recurringID string) (*models.RecurringTransactionResponse, error) {
	rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recurringID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecurringTransactionNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve recurring transaction.")
	}
	res := toRecurringTransactionResponse(rt, c.nowUTC())
	return &res, nil
}

// UpdateRecurringTransaction replaces an existing recurring transaction owned by userID.
func (c *Controller) UpdateRecurringTransaction(ctx context.Context, userID, recurringID string, req models.RecurringTransactionRequest) (*models.RecurringTransactionResponse, error) {
	existing, err := c.repo.GetRecurringTransactionByID(ctx, userID, recurringID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecurringTransactionNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve recurring transaction.")
	}
	updated, err := c.validateAndBuildRecurring(ctx, userID, recurringID, req, existing.CreatedAt, existing.TransferAccountID)
	if err != nil {
		return nil, err
	}
	if err := c.repo.UpdateRecurringTransaction(ctx, updated); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecurringTransactionNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update recurring transaction.")
	}
	trace.LogInfo(ctx, "Updated recurring transaction %s for user %s", recurringID, userID)
	c.syncBudgetsForRecurringChange(ctx, userID, recurringID)
	res := toRecurringTransactionResponse(updated, c.nowUTC())
	return &res, nil
}

// DeleteRecurringTransaction deletes a recurring transaction owned by userID.
func (c *Controller) DeleteRecurringTransaction(ctx context.Context, userID, recurringID string) error {
	linkedBudgets, _ := c.repo.ListBudgetIDsByRecurringTransactionID(ctx, recurringID)
	if err := c.repo.DeleteRecurringTransaction(ctx, userID, recurringID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRecurringTransactionNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete recurring transaction.")
	}
	c.syncBudgetsByIDs(ctx, userID, linkedBudgets)
	trace.LogInfo(ctx, "Deleted recurring transaction %s for user %s", recurringID, userID)
	return nil
}

func resolveRecurringApplyTarget(rt *models.RecurringTransaction, reqAccountID *string) (string, *string, error) {
	if reqAccountID != nil && strings.TrimSpace(*reqAccountID) != "" {
		target := strings.TrimSpace(*reqAccountID)
		if err := validateUUID(target, "account_id"); err != nil {
			return "", nil, err
		}
		var catID *string
		if rt.AccountID != nil && *rt.AccountID == target {
			catID = rt.CategoryID
		}
		return target, catID, nil
	}
	if rt.AccountID == nil || strings.TrimSpace(*rt.AccountID) == "" {
		return "", nil, NewAppError(http.StatusBadRequest, "RECURRING_NO_ACCOUNT", "Recurring transaction is not linked to an account.")
	}
	return *rt.AccountID, rt.CategoryID, nil
}

func parseRecurringApplyDates(req models.RecurringTransactionApplyRequest, now time.Time) (string, *string, error) {
	applyDate := now.Format("2006-01-02")
	parsed, err := parseOptionalDateStr(req.Date, "INVALID_DATE", "date must be formatted as YYYY-MM-DD.")
	if err != nil {
		return "", nil, err
	}
	if parsed != nil {
		applyDate = *parsed
	}
	dateCleared, err := parseOptionalDateStr(req.DateCleared, "INVALID_DATE", "date_cleared must be formatted as YYYY-MM-DD.")
	if err != nil {
		return "", nil, err
	}
	return applyDate, dateCleared, nil
}

func buildApplyRecurringResponse(
	rt *models.RecurringTransaction,
	rec *models.CheckingRecord,
	transferRec *models.CheckingRecord,
	transferFlow *models.AccountSnapshotFlow,
	now time.Time,
) *models.RecurringTransactionApplyResponse {
	res := &models.RecurringTransactionApplyResponse{
		RecurringTransaction: toRecurringTransactionResponse(rt, now),
		Record:               toCheckingRecordResponse(rec),
	}
	if transferRec != nil {
		tr := toCheckingRecordResponse(transferRec)
		res.TransferRecord = &tr
	}
	if transferFlow != nil {
		res.TransferSnapshotFlow = toAccountSnapshotFlowResponse(transferFlow)
	}
	return res
}

func (c *Controller) loadRecurringForApply(ctx context.Context, userID, recurringID string, req models.RecurringTransactionApplyRequest) (*models.RecurringTransaction, *models.Account, *string, error) {
	rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recurringID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, nil, ErrRecurringTransactionNotFound
		}
		return nil, nil, nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve recurring transaction.")
	}
	targetAccID, catID, err := resolveRecurringApplyTarget(rt, req.AccountID)
	if err != nil {
		return nil, nil, nil, err
	}
	sourceAcc, err := c.verifyWritableRecordAccount(ctx, userID, targetAccID)
	if err != nil {
		return nil, nil, nil, err
	}
	return rt, sourceAcc, catID, nil
}

// ApplyRecurringTransactionToAccount creates a checking record on the target account (plus any paired
// destination transfer checking record or snapshot cash flow) and updates last_date_applied atomically.
func (c *Controller) ApplyRecurringTransactionToAccount(ctx context.Context, userID, recurringID string, req models.RecurringTransactionApplyRequest) (*models.RecurringTransactionApplyResponse, error) {
	rt, sourceAcc, catID, err := c.loadRecurringForApply(ctx, userID, recurringID, req)
	if err != nil {
		return nil, err
	}
	now := c.nowUTC()
	applyDate, dateCleared, err := parseRecurringApplyDates(req, now)
	if err != nil {
		return nil, err
	}
	transferRec, transferFlow, err := c.buildRecurringTransferLeg(ctx, userID, rt, sourceAcc, applyDate, dateCleared, now)
	if err != nil {
		return nil, err
	}
	rtID := rt.ID
	isTransfer := rt.TransferAccountID != nil && strings.TrimSpace(*rt.TransferAccountID) != ""
	rec := &models.CheckingRecord{
		ID: uuid.New().String(), AccountID: sourceAcc.ID, CategoryID: catID,
		RecurringTransactionID: &rtID, ExcludeFromBudget: isTransfer,
		Value: rt.Amount, DateSent: applyDate, DateCleared: dateCleared,
		Entity: rt.Entity, Description: rt.Description, CreatedAt: now, UpdatedAt: now,
	}
	rt.LastDateApplied = &applyDate
	rt.UpdatedAt = now
	if err := c.repo.ApplyRecurringTransactionToAccount(ctx, rt, rec, transferRec, transferFlow); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to apply recurring transaction to account.")
	}
	trace.LogInfo(ctx, "Applied recurring transaction %s to account %s as record %s", rt.ID, sourceAcc.ID, rec.ID)
	return buildApplyRecurringResponse(rt, rec, transferRec, transferFlow, now), nil
}
