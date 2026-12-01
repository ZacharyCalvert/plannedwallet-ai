package models

import (
	"time"
)

// User domain model
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	TOTPSecret   string    `json:"-"`
	TokenVersion int       `json:"-"`
	LastTOTPStep int64     `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// Subscription domain model representing a user's subscription.
type Subscription struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	PaidDate       string    `json:"paid_date"`
	SubscriberEnds string    `json:"subscriber_ends"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// UserRegistrationRequest represents the payload to register a new user.
type UserRegistrationRequest struct {
	Username        string `json:"username" binding:"required,min=3,max=50"`
	Email           string `json:"email" binding:"required,email,max=255"`
	Password        string `json:"password" binding:"required,min=10"`
	CaptchaID       string `json:"captcha_id,omitempty"`
	CaptchaSolution string `json:"captcha_solution,omitempty"`
}

// CaptchaResponse represents the challenge returned to the client.
type CaptchaResponse struct {
	ID    string `json:"id"`
	Image string `json:"image"`
}

// UserResponse represents the public user info returned after registration.
type UserResponse struct {
	ID              string    `json:"id"`
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	TOTPSecret      string    `json:"totp_secret,omitempty"`
	TOTPURL         string    `json:"totp_url,omitempty"`
	RecoveryPhrase  string    `json:"recovery_phrase,omitempty"`
	RecoveryKeyHint string    `json:"recovery_key_hint,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// TokenExchangeRequest represents the body when exchanging credentials for a JWT.
type TokenExchangeRequest struct {
	Password string `json:"password" binding:"required"`
	TOTPCode string `json:"totp_code" binding:"required"`
}

// TokenRefreshRequest holds optional parameters for exchanging an active JWT for a new JWT.
// Setting Downgrade to true issues a basic (subscriber=false) session token with no in-session upgrade path.
type TokenRefreshRequest struct {
	Downgrade bool `json:"downgrade,omitempty"`
}

// TokenResponse contains the issued JWT access token.
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// PolicyAgreement represents a ledger entry capturing user acceptance of Terms, Privacy Policy, and US adult consumer eligibility.
type PolicyAgreement struct {
	ID                       string    `json:"id"`
	UserID                   string    `json:"user_id"`
	TermsSHA256              string    `json:"terms_sha256"`
	PrivacySHA256            string    `json:"privacy_sha256"`
	TermsApproved            bool      `json:"terms_approved"`
	PrivacyApproved          bool      `json:"privacy_approved"`
	USAdultConsumerConfirmed bool      `json:"us_adult_consumer_confirmed"`
	Active                   bool      `json:"active"`
	ClientIP                 string    `json:"client_ip"`
	AgreedAt                 time.Time `json:"agreed_at"`
}

// PolicyAgreementRequest represents the payload submitted by a user approving Terms, Privacy Policy, and 18+ US consumer status.
type PolicyAgreementRequest struct {
	TermsApproved            *bool  `json:"terms_approved" binding:"required"`
	PrivacyApproved          *bool  `json:"privacy_approved" binding:"required"`
	USAdultConsumerConfirmed *bool  `json:"us_adult_consumer_confirmed" binding:"required"`
	TermsSHA256              string `json:"terms_sha256" binding:"required"`
	PrivacySHA256            string `json:"privacy_sha256" binding:"required"`
}

// PolicyAgreementResponse represents a recorded policy agreement returned by the API.
type PolicyAgreementResponse struct {
	ID                       string    `json:"id"`
	UserID                   string    `json:"user_id"`
	TermsSHA256              string    `json:"terms_sha256"`
	PrivacySHA256            string    `json:"privacy_sha256"`
	TermsApproved            bool      `json:"terms_approved"`
	PrivacyApproved          bool      `json:"privacy_approved"`
	USAdultConsumerConfirmed bool      `json:"us_adult_consumer_confirmed"`
	Active                   bool      `json:"active"`
	ClientIP                 string    `json:"client_ip"`
	AgreedAt                 time.Time `json:"agreed_at"`
}

// UserRecoveryKey represents a ledger entry for a single-use hashed 12-word recovery phrase.
type UserRecoveryKey struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	KeyHash   string     `json:"-"`
	KeyHint   string     `json:"key_hint"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"created_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	UsedIP    string     `json:"used_ip,omitempty"`
}

// AccountRecoveryRequest represents the unauthenticated payload to reset password and MFA via a recovery phrase.
type AccountRecoveryRequest struct {
	RecoveryPhrase  string `json:"recovery_phrase" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=10"`
	CaptchaID       string `json:"captcha_id,omitempty"`
	CaptchaSolution string `json:"captcha_solution,omitempty"`
}

// AccountRecoveryResponse returns newly provisioned MFA and single-use rotated recovery credentials.
type AccountRecoveryResponse struct {
	Username        string `json:"username"`
	TOTPSecret      string `json:"totp_secret"`
	TOTPURL         string `json:"totp_url"`
	RecoveryPhrase  string `json:"recovery_phrase"`
	RecoveryKeyHint string `json:"recovery_key_hint"`
}

// RotateRecoveryKeyRequest authenticates a signed-in user before rotating their active recovery phrase.
type RotateRecoveryKeyRequest struct {
	Password string `json:"password" binding:"required"`
	TOTPCode string `json:"totp_code" binding:"required"`
}

// RotateRecoveryKeyResponse returns the newly issued recovery phrase and masked hint once.
type RotateRecoveryKeyResponse struct {
	RecoveryPhrase  string    `json:"recovery_phrase"`
	RecoveryKeyHint string    `json:"recovery_key_hint"`
	CreatedAt       time.Time `json:"created_at"`
}

// ChangePasswordRequest authenticates the signed-in user via old password, TOTP, and CAPTCHA to change password.
type ChangePasswordRequest struct {
	OldPassword        string `json:"old_password" binding:"required"`
	NewPassword        string `json:"new_password" binding:"required"`
	NewPasswordConfirm string `json:"new_password_confirm" binding:"required"`
	TOTPCode           string `json:"totp_code" binding:"required"`
	CaptchaID          string `json:"captcha_id,omitempty"`
	CaptchaSolution    string `json:"captcha_solution,omitempty"`
}

// ChangePasswordResponse confirms a successful password change.
type ChangePasswordResponse struct {
	Message   string    `json:"message"`
	UpdatedAt time.Time `json:"updated_at"`
}
