package controller_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func setupAlertTestController(t *testing.T, fixedNow time.Time) (*controller.Controller, *repository.MemoryRepository, string, string, string) {
	t.Helper()
	repo := repository.NewMemoryRepository()
	authSvc := auth.NewService("test-secret-key-for-alerts", auth.DefaultExpirationSeconds)
	ctrl := controller.NewController(repo, authSvc)
	ctrl.SetClock(func() time.Time { return fixedNow })

	ctx := context.Background()
	owner := &models.User{ID: "u-owner", Username: "owner_u", Email: "owner@example.com", PasswordHash: "h", CreatedAt: fixedNow}
	reader := &models.User{ID: "u-reader", Username: "reader_u", Email: "reader@example.com", PasswordHash: "h", CreatedAt: fixedNow}
	other := &models.User{ID: "u-other", Username: "other_u", Email: "other@example.com", PasswordHash: "h", CreatedAt: fixedNow}
	for _, u := range []*models.User{owner, reader, other} {
		if err := repo.CreateUser(ctx, u); err != nil {
			t.Fatalf("CreateUser failed: %v", err)
		}
	}
	return ctrl, repo, owner.ID, reader.ID, other.ID
}

func assertAlertAppError(t *testing.T, err error, status int, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error status=%d code=%s, got nil", status, code)
	}
	appErr, ok := err.(*controller.AppError)
	if !ok {
		t.Fatalf("expected *controller.AppError, got %T: %v", err, err)
	}
	if appErr.Status != status || appErr.Code != code {
		t.Fatalf("expected status=%d code=%s, got status=%d code=%s (%s)", status, code, appErr.Status, appErr.Code, appErr.Message)
	}
}

func TestCreditCardAlerts_CreateAndNonCreditCardRejection(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	ctrl, _, ownerID, _, _ := setupAlertTestController(t, now)
	ctx := context.Background()

	// Day 15 with as_of_date 2026-03-10 -> 2026-03-15
	day15 := 15
	acc, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Everyday Card", Type: "credit card", Description: "Monthly card", AlertDay: &day15, AsOfDate: "2026-03-10",
	})
	if err != nil {
		t.Fatalf("CreateAccount credit card failed: %v", err)
	}
	if acc.AlertOn == nil || *acc.AlertOn != "2026-03-15" || acc.AlertDay == nil || *acc.AlertDay != 15 {
		t.Fatalf("expected alert_on=2026-03-15 alert_day=15, got %v / %v", acc.AlertOn, acc.AlertDay)
	}

	// Day 5 with as_of_date 2026-03-10 -> next month 2026-04-05
	day5 := 5
	acc2, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Travel Card", Type: "credit card", Description: "Travel expenses", AlertDay: &day5, AsOfDate: "2026-03-10",
	})
	if err != nil {
		t.Fatalf("CreateAccount credit card 2 failed: %v", err)
	}
	if acc2.AlertOn == nil || *acc2.AlertOn != "2026-04-05" {
		t.Fatalf("expected alert_on=2026-04-05, got %v", acc2.AlertOn)
	}

	// Non-credit-card account rejects alert fields
	_, err = ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Main Checking", Type: "checking", Description: "Primary checking", AlertDay: &day15,
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")
}

func TestCreditCardAlerts_MarkPaidClampingAndRBAC(t *testing.T) {
	now := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)
	ctrl, repo, ownerID, readerID, otherID := setupAlertTestController(t, now)
	ctx := context.Background()

	day31 := 31
	startOn := "2026-01-31"
	acc, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Rewards Card", Type: "credit card", Description: "Rewards card", AlertOn: &startOn, AlertDay: &day31,
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// Share with read-only user
	if err := repo.GrantAccountAccess(ctx, &models.AccountAccess{
		ID: "aa-1", AccountID: acc.ID, UserID: readerID, AccessLevel: models.AccessLevelRead, CreatedAt: now,
	}); err != nil {
		t.Fatalf("GrantAccountAccess failed: %v", err)
	}

	// Read-only user gets 403; non-member gets 404
	_, err = ctrl.MarkAccountAlertPaid(ctx, readerID, acc.ID, models.AccountAlertPaidRequest{})
	assertAlertAppError(t, err, http.StatusForbidden, "FORBIDDEN")
	_, err = ctrl.MarkAccountAlertPaid(ctx, otherID, acc.ID, models.AccountAlertPaidRequest{})
	assertAlertAppError(t, err, http.StatusNotFound, "ACCOUNT_NOT_FOUND")

	// 1st Paid: Jan 31 -> Feb 28 (clamped, preserving alert_day=31)
	res1, err := ctrl.MarkAccountAlertPaid(ctx, ownerID, acc.ID, models.AccountAlertPaidRequest{})
	if err != nil {
		t.Fatalf("1st MarkAccountAlertPaid failed: %v", err)
	}
	if res1.AlertOn == nil || *res1.AlertOn != "2026-02-28" || res1.AlertDay == nil || *res1.AlertDay != 31 {
		t.Fatalf("expected 2026-02-28 with alert_day=31, got %v / %v", res1.AlertOn, res1.AlertDay)
	}

	// 2nd Paid: Feb 28 -> Mar 31 (restores day 31!)
	res2, err := ctrl.MarkAccountAlertPaid(ctx, ownerID, acc.ID, models.AccountAlertPaidRequest{})
	if err != nil {
		t.Fatalf("2nd MarkAccountAlertPaid failed: %v", err)
	}
	if res2.AlertOn == nil || *res2.AlertOn != "2026-03-31" || res2.AlertDay == nil || *res2.AlertDay != 31 {
		t.Fatalf("expected 2026-03-31 with alert_day=31, got %v / %v", res2.AlertOn, res2.AlertDay)
	}

	// Patch to clear alert, then MarkAccountAlertPaid fails with ALERT_NOT_CONFIGURED
	cleared, err := ctrl.PatchAccount(ctx, ownerID, acc.ID, models.AccountPatchRequest{
		AlertOn: models.NullableString{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("PatchAccount clear failed: %v", err)
	}
	if cleared.AlertOn != nil || cleared.AlertDay != nil {
		t.Fatalf("expected cleared alerts, got %v / %v", cleared.AlertOn, cleared.AlertDay)
	}
	_, err = ctrl.MarkAccountAlertPaid(ctx, ownerID, acc.ID, models.AccountAlertPaidRequest{})
	assertAlertAppError(t, err, http.StatusBadRequest, "ALERT_NOT_CONFIGURED")
}
