package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

func validateAlertDay(day int) error {
	if day < 1 || day > 31 {
		return NewAppError(http.StatusBadRequest, "INVALID_ALERT_DAY", "alert_day must be between 1 and 31.")
	}
	return nil
}

func parseISODateStrict(raw, code, message string) (time.Time, string, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, "", NewAppError(http.StatusBadRequest, code, message)
	}
	return parsed.UTC(), parsed.Format("2006-01-02"), nil
}

func resolveReferenceDate(asOfDate *string, fallback time.Time) (time.Time, error) {
	if asOfDate == nil || strings.TrimSpace(*asOfDate) == "" {
		return time.Date(fallback.Year(), fallback.Month(), fallback.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	parsed, _, err := parseISODateStrict(*asOfDate, "INVALID_DATE", "as_of_date must be formatted as YYYY-MM-DD.")
	return parsed, err
}

func clampDayInMonth(year int, month time.Month, day int) time.Time {
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func computeInitialAlertOn(ref time.Time, alertDay int) string {
	candidate := clampDayInMonth(ref.Year(), ref.Month(), alertDay)
	refDay := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, time.UTC)
	if candidate.Before(refDay) {
		candidate = clampDayInMonth(ref.Year(), ref.Month()+1, alertDay)
	}
	return candidate.Format("2006-01-02")
}

func advanceAlertOneMonth(alertOn string, alertDay *int) (string, int, error) {
	parsed, _, err := parseISODateStrict(alertOn, "INVALID_DATE", "alert_on must be formatted as YYYY-MM-DD.")
	if err != nil {
		return "", 0, err
	}
	day := parsed.Day()
	if alertDay != nil {
		day = *alertDay
	}
	if err := validateAlertDay(day); err != nil {
		return "", 0, err
	}
	next := clampDayInMonth(parsed.Year(), parsed.Month()+1, day)
	return next.Format("2006-01-02"), day, nil
}

func normalizeOptionalDatePtr(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func resolveSetAlertFields(alertOn *string, alertDay *int, asOfDate *string, now time.Time) (*string, *int, error) {
	if alertDay != nil {
		if err := validateAlertDay(*alertDay); err != nil {
			return nil, nil, err
		}
	}
	var parsedOn time.Time
	var normalizedOn *string
	if alertOn != nil {
		t, formatted, err := parseISODateStrict(*alertOn, "INVALID_DATE", "alert_on must be formatted as YYYY-MM-DD.")
		if err != nil {
			return nil, nil, err
		}
		parsedOn = t
		normalizedOn = &formatted
	}
	if normalizedOn != nil && alertDay != nil {
		day := *alertDay
		return normalizedOn, &day, nil
	}
	if alertDay != nil {
		ref, err := resolveReferenceDate(asOfDate, now)
		if err != nil {
			return nil, nil, err
		}
		computed := computeInitialAlertOn(ref, *alertDay)
		day := *alertDay
		return &computed, &day, nil
	}
	derivedDay := parsedOn.Day()
	return normalizedOn, &derivedDay, nil
}

func supportsAccountAlerts(accType string) bool {
	return accType == "credit card" || accType == "loan"
}

func resolveCreateAccountAlert(accType string, req models.AccountCreationRequest, now time.Time) (*string, *int, error) {
	cleanOn := normalizeOptionalDatePtr(req.AlertOn)
	if cleanOn == nil && req.AlertDay == nil {
		return nil, nil, nil
	}
	if !supportsAccountAlerts(accType) {
		return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Payment alerts are only supported for credit card and loan accounts.")
	}
	return resolveSetAlertFields(cleanOn, req.AlertDay, &req.AsOfDate, now)
}

func resolvePatchAlertFields(existing *models.Account, req models.AccountPatchRequest, now time.Time) (*string, *int, bool, error) {
	if !req.AlertOn.Set && !req.AlertDay.Set {
		return existing.AlertOn, existing.AlertDay, false, nil
	}
	if !supportsAccountAlerts(existing.Type) {
		return nil, nil, false, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Payment alerts are only supported for credit card and loan accounts.")
	}
	onCleared := req.AlertOn.Set && normalizeOptionalDatePtr(req.AlertOn.Value) == nil
	dayCleared := req.AlertDay.Set && req.AlertDay.Value == nil
	if (onCleared && !req.AlertDay.Set) || (dayCleared && !req.AlertOn.Set) || (onCleared && dayCleared) {
		return nil, nil, true, nil
	}
	var inOn *string
	if req.AlertOn.Set && !onCleared {
		inOn = normalizeOptionalDatePtr(req.AlertOn.Value)
	}
	var inDay *int
	if req.AlertDay.Set && !dayCleared {
		inDay = req.AlertDay.Value
	}
	resolvedOn, resolvedDay, err := resolveSetAlertFields(inOn, inDay, &req.AsOfDate, now)
	return resolvedOn, resolvedDay, true, err
}

// MarkAccountAlertPaid advances a credit card or loan account's monthly payment alert by strictly one calendar month.
func (c *Controller) MarkAccountAlertPaid(ctx context.Context, userID, accountID string, req models.AccountAlertPaidRequest) (*models.AccountResponse, error) {
	existing, err := c.verifyAccountAccess(ctx, userID, accountID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	if !supportsAccountAlerts(existing.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Payment alerts are only supported for credit card and loan accounts.")
	}
	if existing.AlertOn == nil || strings.TrimSpace(*existing.AlertOn) == "" {
		return nil, NewAppError(http.StatusBadRequest, "ALERT_NOT_CONFIGURED", "This account does not have an active payment alert.")
	}
	nextOn, nextDay, err := advanceAlertOneMonth(*existing.AlertOn, existing.AlertDay)
	if err != nil {
		return nil, err
	}
	now := c.nowUTC()
	paidRef, err := resolveReferenceDate(&req.AsOfDate, now)
	if err != nil {
		return nil, err
	}
	updated, err := c.repo.UpdateAccountAlert(ctx, accountID, &nextOn, &nextDay, now)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		trace.LogError(ctx, err, "Failed to advance account alert %s", accountID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update account alert.")
	}
	if err := c.stampLoanLastPaidOnAlert(ctx, updated, paidRef.Format("2006-01-02"), now); err != nil {
		return nil, err
	}
	trace.LogInfo(ctx, "Account %s alert marked paid (next=%s day=%d) by user %s", accountID, nextOn, nextDay, userID)
	return toAccountResponse(updated), nil
}

func (c *Controller) stampLoanLastPaidOnAlert(ctx context.Context, acc *models.Account, paidStr string, now time.Time) error {
	if acc.Type != "loan" || acc.LoanDetails == nil {
		return nil
	}
	d := *acc.LoanDetails
	d.LastPaidDate = &paidStr
	d.UpdatedAt = now
	if err := c.repo.UpsertLoanDetails(ctx, &d); err != nil {
		trace.LogError(ctx, err, "Failed to stamp last_paid_date for loan %s", acc.ID)
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update loan last paid date.")
	}
	acc.LoanDetails = &d
	return nil
}
