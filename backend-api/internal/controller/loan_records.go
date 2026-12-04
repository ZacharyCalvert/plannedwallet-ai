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
	"github.com/plannedwallet/internal/trace"
)

var ErrLoanRecordNotFound = NewAppError(http.StatusNotFound, "LOAN_RECORD_NOT_FOUND", "Loan record not found.")

func toLoanRecordResponse(r *models.LoanRecord) *models.LoanRecordResponse {
	return &models.LoanRecordResponse{
		ID:                 r.ID,
		AccountID:          r.AccountID,
		PaymentDate:        r.PaymentDate,
		PaymentAmount:      r.PaymentAmount,
		PrincipalRemaining: r.PrincipalRemaining,
		Description:        r.Description,
		CreatedAt:          r.CreatedAt,
		UpdatedAt:          r.UpdatedAt,
	}
}

func (c *Controller) verifyLoanAccount(ctx context.Context, userID, accountID string, minLevel models.AccessLevel) (*models.Account, error) {
	acc, err := c.verifyAccountAccess(ctx, userID, accountID, minLevel)
	if err != nil {
		return nil, err
	}
	if acc.Type != "loan" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Account is not a loan account.")
	}
	return acc, nil
}

func validateLoanRecordFields(req models.LoanRecordRequest, loanStartDate string) (string, string, error) {
	_, payDate, err := parseISODateStrict(req.PaymentDate, "INVALID_DATE", "payment_date must be formatted as YYYY-MM-DD.")
	if err != nil {
		return "", "", err
	}
	if loanStartDate != "" && payDate < loanStartDate {
		return "", "", NewAppError(http.StatusBadRequest, "INVALID_DATE", "payment_date cannot be earlier than the loan start_date.")
	}
	if err := validateLoanAmount(req.PaymentAmount, true, "INVALID_PAYMENT_AMOUNT", "payment_amount"); err != nil {
		return "", "", err
	}
	if err := validateLoanAmount(req.PrincipalRemaining, true, "INVALID_PRINCIPAL", "principal_remaining"); err != nil {
		return "", "", err
	}
	desc, err := validateLoanRecordDescription(req.Description)
	if err != nil {
		return "", "", err
	}
	return payDate, desc, nil
}

func (c *Controller) syncLoanAfterPayment(ctx context.Context, acc *models.Account, payDate string, payAmount float64, advanceAlert bool, now time.Time) (*models.Account, error) {
	updated := acc
	if acc.LoanDetails != nil && payAmount > 0 && (acc.LoanDetails.LastPaidDate == nil || payDate > *acc.LoanDetails.LastPaidDate) {
		d := *acc.LoanDetails
		d.LastPaidDate = &payDate
		d.UpdatedAt = now
		if err := c.repo.UpsertLoanDetails(ctx, &d); err != nil {
			trace.LogError(ctx, err, "Failed to update last_paid_date for loan %s", acc.ID)
			return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update loan details.")
		}
		updated.LoanDetails = &d
	}
	if advanceAlert && acc.AlertOn != nil && strings.TrimSpace(*acc.AlertOn) != "" {
		nextOn, nextDay, err := advanceAlertOneMonth(*acc.AlertOn, acc.AlertDay)
		if err != nil {
			return nil, err
		}
		refreshed, err := c.repo.UpdateAccountAlert(ctx, acc.ID, &nextOn, &nextDay, now)
		if err != nil {
			trace.LogError(ctx, err, "Failed to advance loan alert for %s", acc.ID)
			return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to advance loan alert.")
		}
		updated = refreshed
	}
	return updated, nil
}

// CreateLoanRecord logs a payment and remaining principal observation on a loan account.
func (c *Controller) CreateLoanRecord(ctx context.Context, userID, accountID string, req models.LoanRecordRequest) (*models.LoanRecordCreateResponse, error) {
	acc, err := c.verifyLoanAccount(ctx, userID, accountID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	startDate := ""
	if acc.LoanDetails != nil {
		startDate = acc.LoanDetails.StartDate
	}
	payDate, desc, err := validateLoanRecordFields(req, startDate)
	if err != nil {
		return nil, err
	}

	now := c.nowUTC()
	rec := &models.LoanRecord{
		ID:                 uuid.New().String(),
		AccountID:          accountID,
		PaymentDate:        payDate,
		PaymentAmount:      req.PaymentAmount,
		PrincipalRemaining: req.PrincipalRemaining,
		Description:        desc,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := c.repo.CreateLoanRecord(ctx, rec); err != nil {
		trace.LogError(ctx, err, "Failed to create loan record for account %s", accountID)
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create loan record.")
	}
	updatedAcc, err := c.syncLoanAfterPayment(ctx, acc, payDate, req.PaymentAmount, req.AdvanceAlert, now)
	if err != nil {
		return nil, err
	}
	trace.LogInfo(ctx, "Loan record %s created for account %s (payment=%v principal=%v)", rec.ID, accountID, rec.PaymentAmount, rec.PrincipalRemaining)
	return &models.LoanRecordCreateResponse{
		Record:  toLoanRecordResponse(rec),
		Account: toAccountResponse(updatedAcc),
	}, nil
}

// ListLoanRecords returns chronological payment/principal records for a loan account.
func (c *Controller) ListLoanRecords(ctx context.Context, userID, accountID string, startDate, endDate *string) ([]*models.LoanRecordResponse, error) {
	if _, err := c.verifyLoanAccount(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	sDate, err := resolveOptionalISODate(startDate, "INVALID_DATE", "start_date")
	if err != nil {
		return nil, err
	}
	eDate, err := resolveOptionalISODate(endDate, "INVALID_DATE", "end_date")
	if err != nil {
		return nil, err
	}
	records, err := c.repo.ListLoanRecords(ctx, accountID, sDate, eDate)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list loan records.")
	}
	res := make([]*models.LoanRecordResponse, 0, len(records))
	for _, r := range records {
		res = append(res, toLoanRecordResponse(r))
	}
	return res, nil
}

// GetLoanRecord retrieves a single loan ledger record by ID.
func (c *Controller) GetLoanRecord(ctx context.Context, userID, accountID, recordID string) (*models.LoanRecordResponse, error) {
	if err := validateUUID(recordID, "recordId"); err != nil {
		return nil, err
	}
	if _, err := c.verifyLoanAccount(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	rec, err := c.repo.GetLoanRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrLoanRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve loan record.")
	}
	return toLoanRecordResponse(rec), nil
}

// UpdateLoanRecord updates an existing loan payment/principal ledger record.
func (c *Controller) UpdateLoanRecord(ctx context.Context, userID, accountID, recordID string, req models.LoanRecordRequest) (*models.LoanRecordResponse, error) {
	if err := validateUUID(recordID, "recordId"); err != nil {
		return nil, err
	}
	acc, err := c.verifyLoanAccount(ctx, userID, accountID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	existing, err := c.repo.GetLoanRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrLoanRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve loan record.")
	}
	startDate := ""
	if acc.LoanDetails != nil {
		startDate = acc.LoanDetails.StartDate
	}
	payDate, desc, err := validateLoanRecordFields(req, startDate)
	if err != nil {
		return nil, err
	}
	now := c.nowUTC()
	updated := &models.LoanRecord{
		ID:                 existing.ID,
		AccountID:          existing.AccountID,
		PaymentDate:        payDate,
		PaymentAmount:      req.PaymentAmount,
		PrincipalRemaining: req.PrincipalRemaining,
		Description:        desc,
		CreatedAt:          existing.CreatedAt,
		UpdatedAt:          now,
	}
	if err := c.repo.UpdateLoanRecord(ctx, updated); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update loan record.")
	}
	if _, err := c.syncLoanAfterPayment(ctx, acc, payDate, req.PaymentAmount, false, now); err != nil {
		return nil, err
	}
	return toLoanRecordResponse(updated), nil
}

// DeleteLoanRecord permanently removes a loan ledger record.
func (c *Controller) DeleteLoanRecord(ctx context.Context, userID, accountID, recordID string) error {
	if err := validateUUID(recordID, "recordId"); err != nil {
		return err
	}
	if _, err := c.verifyLoanAccount(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := c.repo.DeleteLoanRecord(ctx, accountID, recordID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrLoanRecordNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete loan record.")
	}
	trace.LogInfo(ctx, "Loan record %s deleted from account %s", recordID, accountID)
	return nil
}
