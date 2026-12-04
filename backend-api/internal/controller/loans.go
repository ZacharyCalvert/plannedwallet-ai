package controller

import (
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/plannedwallet/internal/models"
)

func validateLoanAmount(val float64, allowZero bool, code, label string) error {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return NewAppError(http.StatusBadRequest, code, label+" must be a valid number.")
	}
	if allowZero && val < 0 {
		return NewAppError(http.StatusBadRequest, code, label+" cannot be negative.")
	}
	if !allowZero && val <= 0 {
		return NewAppError(http.StatusBadRequest, code, label+" must be greater than 0.")
	}
	return nil
}

func resolveOptionalISODate(raw *string, code, label string) (*string, error) {
	clean := normalizeOptionalDatePtr(raw)
	if clean == nil {
		return nil, nil
	}
	_, formatted, err := parseISODateStrict(*clean, code, label+" must be formatted as YYYY-MM-DD.")
	if err != nil {
		return nil, err
	}
	return &formatted, nil
}

func resolveTrackingBaseline(startDate string, rawDate *string, rawPrincipal *float64, asOfDate string, now time.Time) (*string, *float64, error) {
	cleanDate := normalizeOptionalDatePtr(rawDate)
	if cleanDate == nil && rawPrincipal == nil {
		return nil, nil, nil
	}
	if rawPrincipal == nil {
		return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_LOAN_DETAILS", "tracking_start_principal is required when tracking_start_date is provided.")
	}
	if err := validateLoanAmount(*rawPrincipal, true, "INVALID_PRINCIPAL", "tracking_start_principal"); err != nil {
		return nil, nil, err
	}
	trackDate, err := resolveBaselineDate(cleanDate, asOfDate, now)
	if err != nil {
		return nil, nil, err
	}
	if trackDate < startDate {
		return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_DATE", "tracking_start_date cannot be earlier than start_date.")
	}
	pVal := *rawPrincipal
	return &trackDate, &pVal, nil
}

func resolveBaselineDate(cleanDate *string, asOfDate string, now time.Time) (string, error) {
	if cleanDate != nil {
		_, formatted, err := parseISODateStrict(*cleanDate, "INVALID_DATE", "tracking_start_date must be formatted as YYYY-MM-DD.")
		return formatted, err
	}
	ref, err := resolveReferenceDate(&asOfDate, now)
	if err != nil {
		return "", err
	}
	return ref.Format("2006-01-02"), nil
}

func resolveCreateLoanDetails(accID, accType string, req models.AccountCreationRequest, now time.Time) (*models.LoanDetails, error) {
	if accType != "loan" {
		if req.LoanDetails != nil {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Loan details are only supported for loan accounts.")
		}
		return nil, nil
	}
	if req.LoanDetails == nil {
		return nil, NewAppError(http.StatusBadRequest, "MISSING_LOAN_DETAILS", "loan_details with start_date and original_principal are required for loan accounts.")
	}
	ld := req.LoanDetails
	_, startDate, err := parseISODateStrict(ld.StartDate, "INVALID_DATE", "start_date must be formatted as YYYY-MM-DD.")
	if err != nil {
		return nil, err
	}
	if err := validateLoanAmount(ld.OriginalPrincipal, false, "INVALID_PRINCIPAL", "original_principal"); err != nil {
		return nil, err
	}
	trackDate, trackPrincipal, err := resolveTrackingBaseline(startDate, ld.TrackingStartDate, ld.TrackingStartPrincipal, req.AsOfDate, now)
	if err != nil {
		return nil, err
	}
	lastPaid, err := resolveOptionalISODate(ld.LastPaidDate, "INVALID_DATE", "last_paid_date")
	if err != nil {
		return nil, err
	}
	return &models.LoanDetails{
		AccountID:              accID,
		StartDate:              startDate,
		OriginalPrincipal:      ld.OriginalPrincipal,
		TrackingStartDate:      trackDate,
		TrackingStartPrincipal: trackPrincipal,
		LastPaidDate:           lastPaid,
		CreatedAt:              now,
		UpdatedAt:              now,
	}, nil
}

func resolvePatchTrackingBaseline(existing *models.LoanDetails, patch *models.LoanDetailsPatchRequest, startDate, asOfDate string, now time.Time) (*string, *float64, error) {
	if !patch.TrackingStartDate.Set && !patch.TrackingStartPrincipal.Set {
		if existing.TrackingStartDate != nil && *existing.TrackingStartDate < startDate {
			return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_DATE", "tracking_start_date cannot be earlier than start_date.")
		}
		return existing.TrackingStartDate, existing.TrackingStartPrincipal, nil
	}
	dateCleared := patch.TrackingStartDate.Set && normalizeOptionalDatePtr(patch.TrackingStartDate.Value) == nil
	prinCleared := patch.TrackingStartPrincipal.Set && patch.TrackingStartPrincipal.Value == nil
	if dateCleared || prinCleared {
		return nil, nil, nil
	}
	nextDate := existing.TrackingStartDate
	if patch.TrackingStartDate.Set {
		nextDate = patch.TrackingStartDate.Value
	}
	nextPrin := existing.TrackingStartPrincipal
	if patch.TrackingStartPrincipal.Set {
		nextPrin = patch.TrackingStartPrincipal.Value
	}
	return resolveTrackingBaseline(startDate, nextDate, nextPrin, asOfDate, now)
}

func resolvePatchLoanBase(existing *models.LoanDetails, patch *models.LoanDetailsPatchRequest) (string, float64, error) {
	startDate := existing.StartDate
	if patch.StartDate != nil {
		_, formatted, err := parseISODateStrict(*patch.StartDate, "INVALID_DATE", "start_date must be formatted as YYYY-MM-DD.")
		if err != nil {
			return "", 0, err
		}
		startDate = formatted
	}
	origPrincipal := existing.OriginalPrincipal
	if patch.OriginalPrincipal != nil {
		if err := validateLoanAmount(*patch.OriginalPrincipal, false, "INVALID_PRINCIPAL", "original_principal"); err != nil {
			return "", 0, err
		}
		origPrincipal = *patch.OriginalPrincipal
	}
	return startDate, origPrincipal, nil
}

func resolvePatchLoanDetails(existing *models.Account, req models.AccountPatchRequest, now time.Time) (*models.LoanDetails, bool, error) {
	if req.LoanDetails == nil {
		return existing.LoanDetails, false, nil
	}
	if existing.Type != "loan" {
		return nil, false, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Loan details are only supported for loan accounts.")
	}
	base := existing.LoanDetails
	if base == nil {
		return nil, false, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Loan details are missing for this account.")
	}
	startDate, origPrincipal, err := resolvePatchLoanBase(base, req.LoanDetails)
	if err != nil {
		return nil, false, err
	}
	trackDate, trackPrincipal, err := resolvePatchTrackingBaseline(base, req.LoanDetails, startDate, req.AsOfDate, now)
	if err != nil {
		return nil, false, err
	}
	lastPaid := base.LastPaidDate
	if req.LoanDetails.LastPaidDate.Set {
		lastPaid, err = resolveOptionalISODate(req.LoanDetails.LastPaidDate.Value, "INVALID_DATE", "last_paid_date")
		if err != nil {
			return nil, false, err
		}
	}
	return &models.LoanDetails{
		AccountID:              existing.ID,
		StartDate:              startDate,
		OriginalPrincipal:      origPrincipal,
		TrackingStartDate:      trackDate,
		TrackingStartPrincipal: trackPrincipal,
		LastPaidDate:           lastPaid,
		CreatedAt:              base.CreatedAt,
		UpdatedAt:              now,
	}, true, nil
}

func isLoanPatchProvided(patch *models.LoanDetailsPatchRequest) bool {
	if patch == nil {
		return false
	}
	return patch.StartDate != nil || patch.OriginalPrincipal != nil ||
		patch.TrackingStartDate.Set || patch.TrackingStartPrincipal.Set || patch.LastPaidDate.Set
}

func validateLoanRecordDescription(raw string) (string, error) {
	desc := strings.TrimSpace(raw)
	if len([]rune(desc)) > 255 {
		return "", NewAppError(http.StatusBadRequest, "INVALID_DESCRIPTION", "Description must not exceed 255 characters.")
	}
	return desc, nil
}
