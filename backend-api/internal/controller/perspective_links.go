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
)

func (c *Controller) canViewPerspectiveAccount(ctx context.Context, p *models.Perspective, viewerID string, acc *models.Account) bool {
	if !c.userHasAccountAccess(ctx, acc, p.UserID) {
		return false
	}
	if viewerID == p.UserID || acc.AdminID == p.UserID {
		return true
	}
	return c.userHasAccountAccess(ctx, acc, viewerID)
}

// ListPerspectiveAccounts returns the full account details linked to a perspective.
func (c *Controller) ListPerspectiveAccounts(ctx context.Context, userID, perspectiveID string) ([]*models.AccountResponse, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	accIDs, err := c.repo.ListPerspectiveAccountIDs(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list accounts.")
	}
	var res []*models.AccountResponse
	for _, accID := range accIDs {
		acc, err := c.repo.GetAccountByID(ctx, accID)
		if err == nil && c.canViewPerspectiveAccount(ctx, p, userID, acc) {
			res = append(res, toAccountResponse(acc))
		}
	}
	return res, nil
}

// LinkPerspectiveAccount links an account to a perspective. Requires edit access on perspective and read on account.
func (c *Controller) LinkPerspectiveAccount(ctx context.Context, userID, perspectiveID, accountID string) error {
	if err := validateUUID(accountID, "account_id"); err != nil {
		return err
	}
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	acc, err := c.verifyAccountAccess(ctx, userID, accountID, models.AccessLevelRead)
	if err != nil {
		return err
	}
	if acc.Type == "loan" {
		return NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Loan accounts cannot be linked to perspectives.")
	}
	pa := &models.PerspectiveAccount{
		ID:            uuid.New().String(),
		PerspectiveID: perspectiveID,
		AccountID:     accountID,
		CreatedAt:     time.Now().UTC(),
	}
	if err := c.repo.AddPerspectiveAccount(ctx, pa); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return ErrAccountAlreadyLinked
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link account.")
	}
	return nil
}

// UnlinkPerspectiveAccount removes an account from a perspective. Requires edit access.
func (c *Controller) UnlinkPerspectiveAccount(ctx context.Context, userID, perspectiveID, accountID string) error {
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := c.repo.RemovePerspectiveAccount(ctx, perspectiveID, accountID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrAccountNotLinked
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink account.")
	}
	return nil
}

func (c *Controller) linkInitialRecurringTransactions(ctx context.Context, userID, pID string, recIDs []string, now time.Time) {
	for _, recID := range recIDs {
		recID = strings.TrimSpace(recID)
		if recID == "" {
			continue
		}
		rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recID)
		if err != nil || rt.UserID != userID {
			continue
		}
		link := &models.PerspectiveRecurringTransaction{
			ID:                     uuid.New().String(),
			PerspectiveID:          pID,
			RecurringTransactionID: recID,
			CreatedAt:              now,
		}
		_ = c.repo.AddPerspectiveRecurringTransaction(ctx, link)
	}
}

// ListPerspectiveRecurringTransactions returns the recurring transactions (bills/income) linked to a perspective.
func (c *Controller) ListPerspectiveRecurringTransactions(ctx context.Context, userID, perspectiveID string) ([]*models.RecurringTransactionResponse, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	recIDs, err := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list recurring transactions.")
	}
	now := time.Now().UTC()
	res := make([]*models.RecurringTransactionResponse, 0, len(recIDs))
	for _, recID := range recIDs {
		rt, err := c.repo.GetRecurringTransactionByID(ctx, p.UserID, recID)
		if err == nil {
			item := toRecurringTransactionResponse(rt, now)
			res = append(res, &item)
		}
	}
	if p.UserID != userID {
		stripRecurringEarmarkFields(res)
	}
	return res, nil
}

// LinkPerspectiveRecurringTransaction links a user-owned recurring transaction (bill/income) to a perspective.
func (c *Controller) LinkPerspectiveRecurringTransaction(ctx context.Context, userID, perspectiveID, recurringID string) error {
	if err := validateUUID(recurringID, "recurring_transaction_id"); err != nil {
		return err
	}
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit)
	if err != nil {
		return err
	}
	if p.UserID != userID {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only the perspective owner can link recurring transactions.")
	}
	rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recurringID)
	if err != nil || rt.UserID != userID {
		return NewAppError(http.StatusNotFound, "RECURRING_TRANSACTION_NOT_FOUND", "Recurring transaction not found.")
	}
	link := &models.PerspectiveRecurringTransaction{
		ID:                     uuid.New().String(),
		PerspectiveID:          perspectiveID,
		RecurringTransactionID: recurringID,
		CreatedAt:              time.Now().UTC(),
	}
	if err := c.repo.AddPerspectiveRecurringTransaction(ctx, link); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return NewAppError(http.StatusConflict, "ALREADY_LINKED", "Recurring transaction is already linked to this perspective.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link recurring transaction.")
	}
	return nil
}

// UnlinkPerspectiveRecurringTransaction removes a recurring transaction from a perspective. Requires edit access.
func (c *Controller) UnlinkPerspectiveRecurringTransaction(ctx context.Context, userID, perspectiveID, recurringID string) error {
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := c.repo.RemovePerspectiveRecurringTransaction(ctx, perspectiveID, recurringID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "NOT_LINKED", "Recurring transaction is not linked to this perspective.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink recurring transaction.")
	}
	return nil
}

// GrantPerspectiveAccess shares or updates access to a perspective. Requires admin access.
func (c *Controller) GrantPerspectiveAccess(ctx context.Context, adminUserID, perspectiveID, targetUserID string, level models.AccessLevel) (*models.PerspectiveAccessResponse, error) {
	if !models.ValidAccessLevels[level] {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCESS_LEVEL", "Access level must be read, edit, or admin.")
	}
	if err := validateUUID(targetUserID, "user_id"); err != nil {
		return nil, err
	}
	p, lvl, err := c.verifyPerspectiveAccess(ctx, adminUserID, perspectiveID, models.AccessLevelAdmin)
	if err != nil {
		return nil, err
	}
	if p.UserID != adminUserID && lvl != models.AccessLevelAdmin {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Only admin can grant access.")
	}
	if _, err := c.repo.GetUserByID(ctx, targetUserID); err != nil {
		return nil, NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Target user not found.")
	}
	now := time.Now().UTC()
	access := &models.PerspectiveAccess{
		ID:            uuid.New().String(),
		PerspectiveID: perspectiveID,
		UserID:        targetUserID,
		AccessLevel:   level,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := c.repo.GrantPerspectiveAccess(ctx, access); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to grant access.")
	}
	return &models.PerspectiveAccessResponse{
		ID:            access.ID,
		PerspectiveID: access.PerspectiveID,
		UserID:        access.UserID,
		AccessLevel:   access.AccessLevel,
		CreatedAt:     access.CreatedAt,
		UpdatedAt:     access.UpdatedAt,
	}, nil
}

// GetPerspectiveAccess retrieves access level for a specific user on a perspective.
func (c *Controller) GetPerspectiveAccess(ctx context.Context, reqUserID, perspectiveID, targetUserID string) (*models.PerspectiveAccessResponse, error) {
	if _, _, err := c.verifyPerspectiveAccess(ctx, reqUserID, perspectiveID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	access, err := c.repo.GetPerspectiveAccess(ctx, perspectiveID, targetUserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "Access grant not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get access.")
	}
	return &models.PerspectiveAccessResponse{
		ID:            access.ID,
		PerspectiveID: access.PerspectiveID,
		UserID:        access.UserID,
		AccessLevel:   access.AccessLevel,
		CreatedAt:     access.CreatedAt,
		UpdatedAt:     access.UpdatedAt,
	}, nil
}

// ListPerspectiveAccess lists all access grants on a perspective. Requires admin access.
func (c *Controller) ListPerspectiveAccess(ctx context.Context, reqUserID, perspectiveID string) ([]*models.PerspectiveAccessResponse, error) {
	if _, _, err := c.verifyPerspectiveAccess(ctx, reqUserID, perspectiveID, models.AccessLevelAdmin); err != nil {
		return nil, err
	}
	list, err := c.repo.ListPerspectiveAccess(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list access.")
	}
	var res []*models.PerspectiveAccessResponse
	for _, a := range list {
		res = append(res, &models.PerspectiveAccessResponse{
			ID:            a.ID,
			PerspectiveID: a.PerspectiveID,
			UserID:        a.UserID,
			AccessLevel:   a.AccessLevel,
			CreatedAt:     a.CreatedAt,
			UpdatedAt:     a.UpdatedAt,
		})
	}
	return res, nil
}

// RevokePerspectiveAccess revokes access from a user. Requires admin access.
func (c *Controller) RevokePerspectiveAccess(ctx context.Context, adminUserID, perspectiveID, targetUserID string) error {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, adminUserID, perspectiveID, models.AccessLevelAdmin)
	if err != nil {
		return err
	}
	if p.UserID != adminUserID && lvl != models.AccessLevelAdmin {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only admin can revoke access.")
	}
	if p.UserID == targetUserID {
		return NewAppError(http.StatusBadRequest, "CANNOT_REVOKE_OWNER", "Cannot revoke owner access.")
	}
	if err := c.repo.RevokePerspectiveAccess(ctx, perspectiveID, targetUserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "Access grant not found.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to revoke access.")
	}
	return nil
}
