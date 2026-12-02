package controller

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/trace"
)

func isTransferDestinationType(accType string) bool {
	return isRecordSupportedAccount(accType) || isCashFlowAccountType(accType)
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

func (c *Controller) verifyTransferDestinationAccount(ctx context.Context, userID, destID string) (*models.Account, error) {
	if err := validateUUID(destID, "transfer_account_id"); err != nil {
		return nil, err
	}
	acc, err := c.verifyAccountAccess(ctx, userID, destID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	if !isTransferDestinationType(acc.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Transfer destination must be a checking, savings, credit card, snapshot, or asset account.")
	}
	return acc, nil
}

func (c *Controller) checkTransferSubscriptionForWrite(ctx context.Context, userID, destID string, existingTransferID *string) error {
	isSub, err := c.resolveSubscriberStatus(ctx, userID)
	if err != nil {
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Error verifying subscriber status.")
	}
	if isSub {
		return nil
	}
	// Allow lapsed subscribers to update unrelated bill fields (or mark paid) without failing on an existing link.
	if existingTransferID != nil && *existingTransferID == destID {
		return nil
	}
	return NewAppError(http.StatusForbidden, "PREMIUM_REQUIRED", "Recurring transfers to destination accounts are available to premium subscribers only.")
}

func validateTransferAccountSyntax(amount float64, sourceAccID, rawTransferAccID *string) (string, error) {
	if rawTransferAccID == nil || strings.TrimSpace(*rawTransferAccID) == "" {
		return "", nil
	}
	if amount >= 0 {
		return "", NewAppError(http.StatusBadRequest, "INVALID_TRANSFER_ACCOUNT", "Transfer destination is only allowed for bills (negative amounts).")
	}
	if sourceAccID == nil || strings.TrimSpace(*sourceAccID) == "" {
		return "", NewAppError(http.StatusBadRequest, "INVALID_TRANSFER_ACCOUNT", "transfer_account_id requires a linked source account_id.")
	}
	trimmed := strings.TrimSpace(*rawTransferAccID)
	if trimmed == *sourceAccID {
		return "", NewAppError(http.StatusBadRequest, "INVALID_TRANSFER_ACCOUNT", "Source and destination transfer accounts must be different.")
	}
	if err := validateUUID(trimmed, "transfer_account_id"); err != nil {
		return "", err
	}
	return trimmed, nil
}

func (c *Controller) resolveRecurringTransferAccount(
	ctx context.Context,
	userID string,
	amount float64,
	sourceAccID, rawTransferAccID, existingTransferAccID *string,
) (*string, error) {
	trimmed, err := validateTransferAccountSyntax(amount, sourceAccID, rawTransferAccID)
	if err != nil || trimmed == "" {
		return nil, err
	}
	if err := c.checkTransferSubscriptionForWrite(ctx, userID, trimmed, existingTransferAccID); err != nil {
		return nil, err
	}
	if _, err := c.verifyTransferDestinationAccount(ctx, userID, trimmed); err != nil {
		return nil, err
	}
	return &trimmed, nil
}

func buildTransferEntity(sourceAcc *models.Account, fallback string) string {
	if sourceAcc != nil && strings.TrimSpace(sourceAcc.Name) != "" {
		return truncateRunes("Transfer from "+strings.TrimSpace(sourceAcc.Name), 255)
	}
	return truncateRunes(strings.TrimSpace(fallback), 255)
}

func buildTransferDescription(rt *models.RecurringTransaction, sourceAcc *models.Account, maxLen int) string {
	if desc := strings.TrimSpace(rt.Description); desc != "" {
		return truncateRunes(desc, maxLen)
	}
	srcName := "linked account"
	if sourceAcc != nil && strings.TrimSpace(sourceAcc.Name) != "" {
		srcName = strings.TrimSpace(sourceAcc.Name)
	}
	if name := strings.TrimSpace(rt.Name); name != "" {
		return truncateRunes(fmt.Sprintf("%s (Transfer from %s)", name, srcName), maxLen)
	}
	return truncateRunes("Transfer from "+srcName, maxLen)
}

func buildDestinationTransferObjects(
	rt *models.RecurringTransaction,
	sourceAcc, destAcc *models.Account,
	applyDate string,
	dateCleared *string,
	now time.Time,
) (*models.CheckingRecord, *models.AccountSnapshotFlow) {
	creditAmt := math.Abs(rt.Amount)
	if isCashFlowAccountType(destAcc.Type) {
		return nil, &models.AccountSnapshotFlow{
			ID:          uuid.New().String(),
			AccountID:   destAcc.ID,
			Amount:      creditAmt,
			FlowDate:    applyDate,
			Description: buildTransferDescription(rt, sourceAcc, 255),
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}
	return &models.CheckingRecord{
		ID:                uuid.New().String(),
		AccountID:         destAcc.ID,
		ExcludeFromBudget: true,
		Value:             creditAmt,
		DateSent:          applyDate,
		DateCleared:       dateCleared,
		Entity:            buildTransferEntity(sourceAcc, rt.Entity),
		Description:       buildTransferDescription(rt, sourceAcc, 500),
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func (c *Controller) buildRecurringTransferLeg(
	ctx context.Context,
	userID string,
	rt *models.RecurringTransaction,
	sourceAcc *models.Account,
	applyDate string,
	dateCleared *string,
	now time.Time,
) (*models.CheckingRecord, *models.AccountSnapshotFlow, error) {
	if rt.TransferAccountID == nil || strings.TrimSpace(*rt.TransferAccountID) == "" {
		return nil, nil, nil
	}
	// Basic or lapsed users still apply the source account deduction; destination transfers require active subscription.
	isSub, err := c.resolveSubscriberStatus(ctx, userID)
	if err != nil {
		return nil, nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Error verifying subscriber status.")
	}
	if !isSub {
		trace.LogInfo(ctx, "Skipping destination transfer leg for recurring transaction %s (user %s is not a subscriber)", rt.ID, userID)
		return nil, nil, nil
	}
	if rt.Amount >= 0 || *rt.TransferAccountID == sourceAcc.ID {
		return nil, nil, NewAppError(http.StatusBadRequest, "INVALID_TRANSFER_ACCOUNT", "Transfer destination must be a different account on a bill (negative amount).")
	}
	destAcc, err := c.verifyTransferDestinationAccount(ctx, userID, *rt.TransferAccountID)
	if err != nil {
		return nil, nil, err
	}
	rec, flow := buildDestinationTransferObjects(rt, sourceAcc, destAcc, applyDate, dateCleared, now)
	return rec, flow, nil
}
