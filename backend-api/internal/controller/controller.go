package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

// AppError represents a domain or business logic error mapped to an HTTP status code.
type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(status int, code, message string) *AppError {
	return &AppError{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

var (
	ErrUserAlreadyExists  = NewAppError(http.StatusConflict, "USER_CONFLICT", "Username or email is already registered.")
	ErrUserNotFound       = NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "No user found matching the provided username.")
	ErrInvalidCredentials = NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username or password.")
	ErrInvalidLogin       = NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username, password, or two-factor authentication code.")
	ErrInvalidTOTP        = NewAppError(http.StatusUnauthorized, "INVALID_TOTP", "Invalid or expired two-factor authentication code.")
	ErrAccountNotFound    = NewAppError(http.StatusNotFound, "ACCOUNT_NOT_FOUND", "No checking account found matching the provided accountId.")
	ErrRecordNotFound     = NewAppError(http.StatusNotFound, "RECORD_NOT_FOUND", "Checking record not found.")
	ErrCaptchaRequired    = NewAppError(http.StatusBadRequest, "CAPTCHA_REQUIRED", "Captcha ID and solution are required.")
	ErrInvalidCaptcha     = NewAppError(http.StatusBadRequest, "INVALID_CAPTCHA", "Invalid or expired CAPTCHA solution.")
)

type Controller struct {
	repo               repository.Repository
	auth               *auth.Service
	requireCaptcha     bool
	enforcePolicy      bool
	enforceTOTPReplay  bool
	subscriberAlwaysOn bool
	subscriberFreeDays int
	termsHash          string
	privacyHash        string
}

func NewController(repo repository.Repository, authService *auth.Service) *Controller {
	return &Controller{
		repo:           repo,
		auth:           authService,
		requireCaptcha: false,
		enforcePolicy:  false,
	}
}

// SetRequireCaptcha configures whether CAPTCHA verification is required for user registration.
func (c *Controller) SetRequireCaptcha(require bool) {
	c.requireCaptcha = require
}

// SetSubscriberAlwaysOn configures whether the subscriber JWT claim is forced to true.
func (c *Controller) SetSubscriberAlwaysOn(alwaysOn bool) {
	c.subscriberAlwaysOn = alwaysOn
}

// SetSubscriberFreeDays configures the number of free subscription days granted on new user registration.
func (c *Controller) SetSubscriberFreeDays(days int) {
	if days < 0 {
		days = 0
	}
	c.subscriberFreeDays = days
}

// SetEnforcePolicy configures whether policy & US-customer ledger verification is enforced.
func (c *Controller) SetEnforcePolicy(enforce bool) {
	c.enforcePolicy = enforce
}

// SetEnforceTOTPReplay configures whether accepted TOTP steps are recorded to block replay within the drift window.
func (c *Controller) SetEnforceTOTPReplay(enforce bool) {
	c.enforceTOTPReplay = enforce
}

// ValidateSessionTokenVersion verifies the authenticated user still exists and the JWT token version matches.
func (c *Controller) ValidateSessionTokenVersion(ctx context.Context, userID string, tokenVersion int) error {
	user, err := c.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusUnauthorized, "TOKEN_REVOKED", "Session is no longer valid.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify session.")
	}
	currentVersion := user.TokenVersion
	if currentVersion <= 0 {
		currentVersion = 1
	}
	if tokenVersion > 0 && tokenVersion != currentVersion {
		return NewAppError(http.StatusUnauthorized, "TOKEN_REVOKED", "Session has been invalidated. Please sign in again.")
	}
	return nil
}

func (c *Controller) verifyUserTOTP(ctx context.Context, user *models.User, totpCode string) bool {
	step, ok := auth.ValidateCodeWithStep(user.TOTPSecret, strings.TrimSpace(totpCode), time.Now())
	if !ok {
		return false
	}
	if !c.enforceTOTPReplay {
		return true
	}
	return c.repo.ConsumeTOTPStep(ctx, user.ID, step) == nil
}

// IsEnforcePolicy reports whether policy & US-customer ledger verification is active.
func (c *Controller) IsEnforcePolicy() bool {
	return c.enforcePolicy
}

// SetTermsHash sets the active SHA-256 hex digest of the Terms of Use PDF (PW_TERMS).
func (c *Controller) SetTermsHash(sha string) {
	c.termsHash = strings.ToLower(strings.TrimSpace(sha))
}

// TermsHash returns the configured SHA-256 hex digest of the Terms of Use PDF.
func (c *Controller) TermsHash() string {
	return c.termsHash
}

// SetPrivacyHash sets the active SHA-256 hex digest of the Privacy & Security Policy PDF (PW_PRIVACY).
func (c *Controller) SetPrivacyHash(sha string) {
	c.privacyHash = strings.ToLower(strings.TrimSpace(sha))
}

// PrivacyHash returns the configured SHA-256 hex digest of the Privacy & Security Policy PDF.
func (c *Controller) PrivacyHash() string {
	return c.privacyHash
}

// HealthCheck verifies that the backing repository/database connection is active and responsive.
func (c *Controller) HealthCheck(ctx context.Context) error {
	return c.repo.Ping(ctx)
}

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

// isRecordSupportedAccount returns true if the account type supports transaction records.
func isRecordSupportedAccount(accType string) bool {
	switch accType {
	case "checking", "savings", "credit card", "credit_card":
		return true
	default:
		return false
	}
}

func (c *Controller) userHasAccountAccess(ctx context.Context, account *models.Account, userID string) bool {
	if account.AdminID == userID {
		return true
	}
	access, err := c.repo.GetAccountAccess(ctx, account.ID, userID)
	return err == nil && access != nil
}

// verifyCheckingAccountAccess verifies access level and that the account supports transaction records.
func (c *Controller) verifyCheckingAccountAccess(ctx context.Context, userID, accountID string, required models.AccessLevel) (*models.Account, error) {
	account, err := c.verifyAccountAccess(ctx, userID, accountID, required)
	if err != nil {
		return nil, err
	}
	if !isRecordSupportedAccount(account.Type) {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCOUNT_TYPE", "Account does not support checking records.")
	}
	return account, nil
}

func toCheckingRecordResponse(r *models.CheckingRecord) models.CheckingRecordResponse {
	return models.CheckingRecordResponse{
		ID:                r.ID,
		AccountID:         r.AccountID,
		CategoryID:        r.CategoryID,
		ReconcileReportID: r.ReconcileReportID,
		Value:             r.Value,
		DateSent:          r.DateSent,
		DateCleared:       r.DateCleared,
		Entity:            r.Entity,
		Description:       r.Description,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

// CreateCheckingRecord creates a checking transaction record under the specified account.
func (c *Controller) CreateCheckingRecord(ctx context.Context, userID, accountID string, req models.CheckingRecordCreateRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	if req.Value == nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_VALUE", "Transaction value is required.")
	}
	entity := strings.TrimSpace(req.Entity)
	if entity == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
	}
	catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	record := &models.CheckingRecord{
		ID:          uuid.New().String(),
		AccountID:   accountID,
		CategoryID:  catID,
		Value:       *req.Value,
		DateSent:    req.DateSent,
		DateCleared: req.DateCleared,
		Entity:      entity,
		Description: strings.TrimSpace(req.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := c.repo.CreateCheckingRecord(ctx, record); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create checking record.")
	}

	res := toCheckingRecordResponse(record)
	return &res, nil
}

// ListCheckingRecords retrieves checking records with optional filters.
func (c *Controller) ListCheckingRecords(ctx context.Context, userID, accountID string, cleared *bool, startDate, endDate *string) ([]models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}

	records, err := c.repo.ListCheckingRecords(ctx, accountID, cleared, startDate, endDate)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve checking records.")
	}

	res := make([]models.CheckingRecordResponse, 0, len(records))
	for _, r := range records {
		res = append(res, toCheckingRecordResponse(r))
	}
	return res, nil
}

// GetCheckingRecord fetches a single checking record by ID.
func (c *Controller) GetCheckingRecord(ctx context.Context, userID, accountID, recordID string) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return nil, err
	}

	record, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}

	res := toCheckingRecordResponse(record)
	return &res, nil
}

// UpdateCheckingRecord updates all mutable fields of an existing checking record.
func (c *Controller) UpdateCheckingRecord(ctx context.Context, userID, accountID, recordID string, req models.CheckingRecordUpdateRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}
	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}
	if req.Value == nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_VALUE", "Transaction value is required.")
	}
	entity := strings.TrimSpace(req.Entity)
	if entity == "" {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
	}
	if err := ensureReconciledUpdateAllowed(existing, *req.Value, req.DateSent, req.DateCleared, entity); err != nil {
		return nil, err
	}
	catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}

	existing.CategoryID = catID
	existing.Value = *req.Value
	existing.DateSent = req.DateSent
	existing.DateCleared = req.DateCleared
	existing.Entity = entity
	existing.Description = strings.TrimSpace(req.Description)
	existing.UpdatedAt = time.Now().UTC()

	if err := c.repo.UpdateCheckingRecord(ctx, existing); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update record.")
	}

	res := toCheckingRecordResponse(existing)
	return &res, nil
}

func (c *Controller) applyCheckingRecordPatch(ctx context.Context, userID string, existing *models.CheckingRecord, req models.CheckingRecordPatchRequest) error {
	if err := ensureReconciledPatchAllowed(existing, req); err != nil {
		return err
	}
	if req.Value != nil {
		existing.Value = *req.Value
	}
	if req.DateSent != nil {
		existing.DateSent = *req.DateSent
	}
	if req.DateCleared != nil {
		if *req.DateCleared != "" {
			existing.DateCleared = req.DateCleared
		} else {
			existing.DateCleared = nil
		}
	}
	if req.CategoryID != nil {
		catID, err := c.resolveCategoryIDForUser(ctx, userID, req.CategoryID)
		if err != nil {
			return err
		}
		existing.CategoryID = catID
	}
	if req.Entity != nil {
		entity := strings.TrimSpace(*req.Entity)
		if entity == "" {
			return NewAppError(http.StatusBadRequest, "INVALID_ENTITY", "entity cannot be empty.")
		}
		existing.Entity = entity
	}
	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}
	existing.UpdatedAt = time.Now().UTC()
	return nil
}

// PatchCheckingRecord partially updates an existing checking record.
func (c *Controller) PatchCheckingRecord(ctx context.Context, userID, accountID, recordID string, req models.CheckingRecordPatchRequest) (*models.CheckingRecordResponse, error) {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return nil, err
	}

	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}

	if err := c.applyCheckingRecordPatch(ctx, userID, existing, req); err != nil {
		return nil, err
	}

	if err := c.repo.UpdateCheckingRecord(ctx, existing); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update record.")
	}

	res := toCheckingRecordResponse(existing)
	return &res, nil
}

// DeleteCheckingRecord deletes a checking record.
func (c *Controller) DeleteCheckingRecord(ctx context.Context, userID, accountID, recordID string) error {
	if _, err := c.verifyCheckingAccountAccess(ctx, userID, accountID, models.AccessLevelEdit); err != nil {
		return err
	}

	existing, err := c.repo.GetCheckingRecordByID(ctx, accountID, recordID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRecordNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve record.")
	}
	if existing.ReconcileReportID != nil {
		return ErrRecordReconciled
	}

	if err := c.repo.DeleteCheckingRecord(ctx, accountID, recordID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRecordNotFound
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete record.")
	}

	return nil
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
