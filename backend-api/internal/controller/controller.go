package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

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
	now                func() time.Time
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
		now:            time.Now,
		requireCaptcha: false,
		enforcePolicy:  false,
	}
}

// SetClock overrides the clock used by the controller (primarily for deterministic testing).
func (c *Controller) SetClock(fn func() time.Time) {
	if fn == nil {
		c.now = time.Now
		return
	}
	c.now = fn
}

func (c *Controller) nowUTC() time.Time {
	if c.now == nil {
		return time.Now().UTC()
	}
	return c.now().UTC()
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
	step, ok := auth.ValidateCodeWithStep(user.TOTPSecret, strings.TrimSpace(totpCode), c.nowUTC())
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
