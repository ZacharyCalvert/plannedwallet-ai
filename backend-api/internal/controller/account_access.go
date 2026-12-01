package controller

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

// ListAccounts retrieves all accounts accessible to the specified user.
func (c *Controller) ListAccounts(ctx context.Context, userID string) ([]*models.AccountResponse, error) {
	accounts, err := c.repo.ListAccountsByUserID(ctx, userID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve accounts.")
	}

	res := make([]*models.AccountResponse, len(accounts))
	for i, acc := range accounts {
		res[i] = &models.AccountResponse{
			ID:          acc.ID,
			AdminID:     acc.AdminID,
			Name:        acc.Name,
			Type:        acc.Type,
			Description: acc.Description,
			CreatedAt:   acc.CreatedAt,
			UpdatedAt:   acc.UpdatedAt,
		}
	}
	return res, nil
}

// GetAccount retrieves a specific account by ID if accessible by the user.
func (c *Controller) GetAccount(ctx context.Context, userID, accountID string) (*models.AccountResponse, error) {
	account, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve account.")
	}

	if account.AdminID != userID {
		access, err := c.repo.GetAccountAccess(ctx, accountID, userID)
		if err != nil || access == nil {
			return nil, ErrAccountNotFound
		}
	}

	return &models.AccountResponse{
		ID:          account.ID,
		AdminID:     account.AdminID,
		Name:        account.Name,
		Type:        account.Type,
		Description: account.Description,
		CreatedAt:   account.CreatedAt,
		UpdatedAt:   account.UpdatedAt,
	}, nil
}

// GrantAccountAccess allows an account admin to grant or update access permissions for another user.
func (c *Controller) GrantAccountAccess(ctx context.Context, adminUserID, accountID, targetUserID string, level models.AccessLevel) (*models.AccountAccessResponse, error) {
	if !models.ValidAccessLevels[level] {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCESS_LEVEL", "Access level must be read, edit, or admin.")
	}
	if err := validateUUID(targetUserID, "user_id"); err != nil {
		return nil, err
	}

	account, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve account.")
	}

	if !c.userHasAccountAccess(ctx, account, adminUserID) {
		return nil, ErrAccountNotFound
	}
	if account.AdminID != adminUserID {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Only the account admin can grant access permissions.")
	}

	if _, err := c.repo.GetUserByID(ctx, targetUserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Target user not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify target user.")
	}

	now := time.Now().UTC()
	access := &models.AccountAccess{
		ID:          uuid.New().String(),
		AccountID:   accountID,
		UserID:      targetUserID,
		AccessLevel: level,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := c.repo.GrantAccountAccess(ctx, access); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to grant account access.")
	}

	return &models.AccountAccessResponse{
		ID:          access.ID,
		AccountID:   access.AccountID,
		UserID:      access.UserID,
		AccessLevel: access.AccessLevel,
		CreatedAt:   access.CreatedAt,
		UpdatedAt:   access.UpdatedAt,
	}, nil
}

// GetAccountAccess retrieves an access grant for a specific user and account.
func (c *Controller) GetAccountAccess(ctx context.Context, requestingUserID, accountID, targetUserID string) (*models.AccountAccessResponse, error) {
	account, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve account.")
	}

	if !c.userHasAccountAccess(ctx, account, requestingUserID) {
		return nil, ErrAccountNotFound
	}
	if account.AdminID != requestingUserID && requestingUserID != targetUserID {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Insufficient permissions to view access details.")
	}

	access, err := c.repo.GetAccountAccess(ctx, accountID, targetUserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "No access grant found for user on this account.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve access details.")
	}

	return &models.AccountAccessResponse{
		ID:          access.ID,
		AccountID:   access.AccountID,
		UserID:      access.UserID,
		AccessLevel: access.AccessLevel,
		CreatedAt:   access.CreatedAt,
		UpdatedAt:   access.UpdatedAt,
	}, nil
}

// RevokeAccountAccess allows an account admin to revoke another user's access to an account.
func (c *Controller) RevokeAccountAccess(ctx context.Context, adminUserID, accountID, targetUserID string) error {
	account, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrAccountNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve account.")
	}

	if !c.userHasAccountAccess(ctx, account, adminUserID) {
		return ErrAccountNotFound
	}
	if account.AdminID != adminUserID {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only the account admin can revoke access.")
	}

	if err := c.repo.RevokeAccountAccess(ctx, accountID, targetUserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "No access grant found to revoke.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to revoke access.")
	}

	return nil
}
