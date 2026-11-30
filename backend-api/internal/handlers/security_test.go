package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/models"
)

func TestSessionInvalidation_OnPasswordChangeAndRecovery(t *testing.T) {
	r, _ := setupTestRouter()

	regBody, _ := json.Marshal(models.UserRegistrationRequest{
		Username: "sess_user", Email: "sess@example.com", Password: "InitialPassword123!",
	})
	wReg := httptest.NewRecorder()
	r.ServeHTTP(wReg, newTestRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(regBody)))
	if wReg.Code != http.StatusCreated {
		t.Fatalf("registration failed: %d %s", wReg.Code, wReg.Body.String())
	}
	var reg models.UserResponse
	_ = json.Unmarshal(wReg.Body.Bytes(), &reg)

	code, _ := auth.GenerateCode(reg.TOTPSecret, time.Now().Unix()/30)
	loginBody, _ := json.Marshal(models.TokenExchangeRequest{Password: "InitialPassword123!", TOTPCode: code})
	wTok := httptest.NewRecorder()
	r.ServeHTTP(wTok, newTestRequest(http.MethodPost, "/api/v1/users/sess_user/token", bytes.NewReader(loginBody)))
	if wTok.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", wTok.Code, wTok.Body.String())
	}
	var tok models.TokenResponse
	_ = json.Unmarshal(wTok.Body.Bytes(), &tok)

	// Change password using valid session
	wChg := doAuthedJSON(t, r, http.MethodPost, "/api/v1/users/sess_user/password", tok.AccessToken, models.ChangePasswordRequest{
		OldPassword:        "InitialPassword123!",
		NewPassword:        "RotatedPassword456!",
		NewPasswordConfirm: "RotatedPassword456!",
		TOTPCode:           code,
	})
	if wChg.Code != http.StatusOK {
		t.Fatalf("password change failed: %d %s", wChg.Code, wChg.Body.String())
	}

	// Previously issued JWT must fail with 401 TOKEN_REVOKED on /token/refresh after password change
	wStaleRef := doAuthedJSON(t, r, http.MethodPost, "/api/v1/users/sess_user/token/refresh", tok.AccessToken, nil)
	if wStaleRef.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for stale JWT on /token/refresh after password change, got %d", wStaleRef.Code)
	}

	// Sign in with new password, then trigger account recovery -> new JWT must also be rejected on /token/refresh
	loginNewBody, _ := json.Marshal(models.TokenExchangeRequest{Password: "RotatedPassword456!", TOTPCode: code})
	wTok2 := httptest.NewRecorder()
	r.ServeHTTP(wTok2, newTestRequest(http.MethodPost, "/api/v1/users/sess_user/token", bytes.NewReader(loginNewBody)))
	var tok2 models.TokenResponse
	_ = json.Unmarshal(wTok2.Body.Bytes(), &tok2)

	recBody, _ := json.Marshal(models.AccountRecoveryRequest{
		RecoveryPhrase: reg.RecoveryPhrase, NewPassword: "RecoveredPassword789!",
	})
	wRec := httptest.NewRecorder()
	r.ServeHTTP(wRec, newTestRequest(http.MethodPost, "/api/v1/users/sess_user/recover", bytes.NewReader(recBody)))
	if wRec.Code != http.StatusOK {
		t.Fatalf("recovery failed: %d %s", wRec.Code, wRec.Body.String())
	}
	wStaleAfterRec := doAuthedJSON(t, r, http.MethodPost, "/api/v1/users/sess_user/token/refresh", tok2.AccessToken, nil)
	if wStaleAfterRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for stale JWT on /token/refresh after account recovery, got %d", wStaleAfterRec.Code)
	}
}

func TestSecurityMiddleware_RateLimitAndMaxBodyBytes(t *testing.T) {
	_ = os.Setenv("PW_USER_AUTH_RATE_LIMIT_PER_MIN", "3")
	defer func() { _ = os.Unsetenv("PW_USER_AUTH_RATE_LIMIT_PER_MIN") }()

	r, _ := setupTestRouter()

	// 1. Per-username auth rate limiting returns 429 on 4th attempt
	badLogin, _ := json.Marshal(models.TokenExchangeRequest{Password: "WrongPass123!", TOTPCode: "123456"})
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, newTestRequest(http.MethodPost, "/api/v1/users/rate_target/token", bytes.NewReader(badLogin)))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i+1, w.Code)
		}
	}
	wLimited := httptest.NewRecorder()
	r.ServeHTTP(wLimited, newTestRequest(http.MethodPost, "/api/v1/users/rate_target/token", bytes.NewReader(badLogin)))
	if wLimited.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests on 4th login attempt, got %d: %s", wLimited.Code, wLimited.Body.String())
	}
	if wLimited.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}

	// 2. Oversized request body (> 1 MiB) is rejected
	oversized := `{"username":"biguser","email":"big@example.com","password":"` + strings.Repeat("A", 1<<20+1024) + `"}`
	wBig := httptest.NewRecorder()
	r.ServeHTTP(wBig, newTestRequest(http.MethodPost, "/api/v1/users", strings.NewReader(oversized)))
	if wBig.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting oversized body, got %d", wBig.Code)
	}
}
