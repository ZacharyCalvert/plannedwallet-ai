package controller_test

import (
	"context"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func setupSnapshotFlowCtrl(t *testing.T, subscriberAlwaysOn bool) (*controller.Controller, *repository.MemoryRepository, *models.UserResponse, *models.AccountResponse) {
	t.Helper()
	repo := repository.NewMemoryRepository()
	authSvc := auth.NewService("test-secret-123456", 900)
	ctrl := controller.NewController(repo, authSvc)
	ctrl.SetSubscriberAlwaysOn(subscriberAlwaysOn)
	ctx := context.Background()

	owner, err := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "snap_flow_owner", Email: "snap_flow_owner@example.com", Password: "ValidPassword123!",
	})
	if err != nil {
		t.Fatalf("RegisterUser failed: %v", err)
	}
	acc, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Trading Portfolio", Type: "snapshot", Description: "Brokerage snapshot",
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	return ctrl, repo, owner, acc
}

func TestAccountSnapshotFlows_PremiumGating(t *testing.T) {
	ctrl, repo, owner, acc := setupSnapshotFlowCtrl(t, false)
	ctx := context.Background()

	amt := 10000.0
	_, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &amt, FlowDate: "2026-01-10", Description: "Initial funding",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	_, err = ctrl.ListAccountSnapshotFlows(ctx, owner.ID, acc.ID, nil, nil)
	assertAppErrorStatus(t, err, http.StatusForbidden)

	// Activate subscription -> operations succeed
	_ = repo.CreateSubscription(ctx, &models.Subscription{
		ID: "sub-snap-flow-1", UserID: owner.ID, PaidDate: "2026-01-01", SubscriberEnds: "2099-12-31",
	})
	created, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &amt, FlowDate: "2026-01-10", Description: "Initial funding",
	})
	if err != nil {
		t.Fatalf("expected create to succeed for subscriber, got %v", err)
	}
	if created.Amount != 10000.0 || created.FlowDate != "2026-01-10" {
		t.Fatalf("unexpected created flow: %+v", created)
	}
}

func TestAccountSnapshotFlows_CRUDAndValidation(t *testing.T) {
	ctrl, _, owner, acc := setupSnapshotFlowCtrl(t, true)
	ctx := context.Background()

	// Validation: zero, NaN, bad date, description > 255
	zero := 0.0
	_, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &zero, FlowDate: "2026-01-10",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	nanVal := math.NaN()
	_, err = ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &nanVal, FlowDate: "2026-01-10",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	inAmt := 10000.0
	_, err = ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "not-a-date",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	_, err = ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "2026-01-10", Description: strings.Repeat("a", 256),
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	// Non-snapshot account rejected with 400
	chk, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Everyday Checking", Type: "checking", Description: "Primary checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	_, err = ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, chk.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "2026-01-10",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	// Asset account is also supported for money-in / money-out cash flows
	astAcc, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Digital Asset Portfolio", Type: "asset", Description: "Multi-asset holdings",
	})
	if err != nil {
		t.Fatalf("CreateAccount asset failed: %v", err)
	}
	astFlow, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, astAcc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "2026-01-12", Description: "Asset funding",
	})
	if err != nil || astFlow.Amount != 10000.0 || astFlow.AccountID != astAcc.ID {
		t.Fatalf("expected cash flow on asset account to succeed, got %+v (%v)", astFlow, err)
	}

	// Create two flows on the same date + one withdrawal
	f1, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "2026-01-10", Description: "  First deposit  ",
	})
	if err != nil {
		t.Fatalf("create f1 failed: %v", err)
	}
	if f1.Description != "First deposit" {
		t.Fatalf("expected trimmed description, got %q", f1.Description)
	}

	inAmt2 := 5000.0
	if _, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt2, FlowDate: "2026-01-10", Description: "Second deposit",
	}); err != nil {
		t.Fatalf("same-day create failed: %v", err)
	}

	outAmt := -3000.0
	f3, err := ctrl.CreateAccountSnapshotFlow(ctx, owner.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &outAmt, FlowDate: "2026-02-01", Description: "Cash out",
	})
	if err != nil {
		t.Fatalf("withdrawal create failed: %v", err)
	}

	// List all + date filter
	all, err := ctrl.ListAccountSnapshotFlows(ctx, owner.ID, acc.ID, nil, nil)
	if err != nil || len(all) != 3 {
		t.Fatalf("expected 3 flows, got %d (%v)", len(all), err)
	}
	start := "2026-02-01"
	filtered, err := ctrl.ListAccountSnapshotFlows(ctx, owner.ID, acc.ID, &start, nil)
	if err != nil || len(filtered) != 1 || filtered[0].ID != f3.ID {
		t.Fatalf("expected 1 filtered flow, got %+v (%v)", filtered, err)
	}

	// Get + Update + Delete
	got, err := ctrl.GetAccountSnapshotFlow(ctx, owner.ID, acc.ID, f3.ID)
	if err != nil || got.Amount != -3000.0 {
		t.Fatalf("GetAccountSnapshotFlow failed: %+v (%v)", got, err)
	}
	newAmt := -3500.0
	newDesc := "Updated cash out"
	newDate := "2026-02-05"
	updated, err := ctrl.UpdateAccountSnapshotFlow(ctx, owner.ID, acc.ID, f3.ID, models.AccountSnapshotFlowUpdateRequest{
		Amount: &newAmt, FlowDate: &newDate, Description: &newDesc,
	})
	if err != nil || updated.Amount != -3500.0 || updated.FlowDate != "2026-02-05" || updated.Description != "Updated cash out" {
		t.Fatalf("UpdateAccountSnapshotFlow failed: %+v (%v)", updated, err)
	}

	if err := ctrl.DeleteAccountSnapshotFlow(ctx, owner.ID, acc.ID, f3.ID); err != nil {
		t.Fatalf("DeleteAccountSnapshotFlow failed: %v", err)
	}
	_, err = ctrl.GetAccountSnapshotFlow(ctx, owner.ID, acc.ID, f3.ID)
	assertAppErrorStatus(t, err, http.StatusNotFound)
}

func TestAccountSnapshotFlows_AccessControl(t *testing.T) {
	ctrl, _, owner, acc := setupSnapshotFlowCtrl(t, true)
	ctx := context.Background()

	reader, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "snap_flow_reader", Email: "snap_flow_reader@example.com", Password: "ValidPassword123!",
	})
	editor, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "snap_flow_editor", Email: "snap_flow_editor@example.com", Password: "ValidPassword123!",
	})
	stranger, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "snap_flow_stranger", Email: "snap_flow_stranger@example.com", Password: "ValidPassword123!",
	})

	_, _ = ctrl.GrantAccountAccess(ctx, owner.ID, acc.ID, reader.ID, models.AccessLevelRead)
	_, _ = ctrl.GrantAccountAccess(ctx, owner.ID, acc.ID, editor.ID, models.AccessLevelEdit)

	// Stranger gets 404 (no enumeration)
	_, err := ctrl.ListAccountSnapshotFlows(ctx, stranger.ID, acc.ID, nil, nil)
	assertAppErrorStatus(t, err, http.StatusNotFound)

	// Reader can list, cannot create
	if _, err := ctrl.ListAccountSnapshotFlows(ctx, reader.ID, acc.ID, nil, nil); err != nil {
		t.Fatalf("reader list failed: %v", err)
	}
	amt := 2500.0
	_, err = ctrl.CreateAccountSnapshotFlow(ctx, reader.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &amt, FlowDate: "2026-03-01",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	// Editor can create and delete
	created, err := ctrl.CreateAccountSnapshotFlow(ctx, editor.ID, acc.ID, models.AccountSnapshotFlowCreateRequest{
		Amount: &amt, FlowDate: "2026-03-01", Description: "Editor deposit",
	})
	if err != nil {
		t.Fatalf("editor create failed: %v", err)
	}
	if err := ctrl.DeleteAccountSnapshotFlow(ctx, editor.ID, acc.ID, created.ID); err != nil {
		t.Fatalf("editor delete failed: %v", err)
	}
}
