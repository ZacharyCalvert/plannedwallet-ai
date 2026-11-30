package controller_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
)

func assertInvalidIDError(t *testing.T, err error, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected 400 INVALID_ID error, got nil", label)
	}
	var appErr *controller.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("%s: expected *controller.AppError, got %T (%v)", label, err, err)
	}
	if appErr.Status != http.StatusBadRequest || appErr.Code != "INVALID_ID" {
		t.Fatalf("%s: expected 400 INVALID_ID, got %d %s (%s)", label, appErr.Status, appErr.Code, appErr.Message)
	}
}

func TestUUIDValidation_SnapshotsAndFlows(t *testing.T) {
	ctrl, _, owner, snapAcc := setupSnapshotFlowCtrl(t, true)
	ctx := context.Background()

	val := 1000.0
	_, err := ctrl.GetAccountSnapshot(ctx, owner.ID, snapAcc.ID, "not-a-uuid")
	assertInvalidIDError(t, err, "GetAccountSnapshot malformed snapshotId")

	_, err = ctrl.UpdateAccountSnapshot(ctx, owner.ID, snapAcc.ID, "not-a-uuid", models.AccountSnapshotUpdateRequest{Value: &val})
	assertInvalidIDError(t, err, "UpdateAccountSnapshot malformed snapshotId")

	err = ctrl.DeleteAccountSnapshot(ctx, owner.ID, snapAcc.ID, "not-a-uuid")
	assertInvalidIDError(t, err, "DeleteAccountSnapshot malformed snapshotId")

	_, err = ctrl.CreateAccountSnapshot(ctx, owner.ID, "not-a-uuid", models.AccountSnapshotCreateRequest{Value: &val, SnapshotDate: "2026-01-01"})
	assertInvalidIDError(t, err, "CreateAccountSnapshot malformed accountId")

	_, err = ctrl.GetAccountSnapshotFlow(ctx, owner.ID, snapAcc.ID, "not-a-uuid")
	assertInvalidIDError(t, err, "GetAccountSnapshotFlow malformed flowId")

	_, err = ctrl.UpdateAccountSnapshotFlow(ctx, owner.ID, snapAcc.ID, "not-a-uuid", models.AccountSnapshotFlowUpdateRequest{Amount: &val})
	assertInvalidIDError(t, err, "UpdateAccountSnapshotFlow malformed flowId")

	err = ctrl.DeleteAccountSnapshotFlow(ctx, owner.ID, snapAcc.ID, "not-a-uuid")
	assertInvalidIDError(t, err, "DeleteAccountSnapshotFlow malformed flowId")

	_, err = ctrl.ListAccountSnapshotFlows(ctx, owner.ID, "not-a-uuid", nil, nil)
	assertInvalidIDError(t, err, "ListAccountSnapshotFlows malformed accountId")
}

func TestUUIDValidation_RequestBodyFields(t *testing.T) {
	ctrl, _, owner, snapAcc := setupSnapshotFlowCtrl(t, true)
	ctx := context.Background()

	chk, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Everyday Checking", Type: "checking", Description: "Checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	astAcc, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Precious Metals", Type: "asset", Description: "Assets",
	})
	if err != nil {
		t.Fatalf("CreateAccount asset failed: %v", err)
	}

	badID := "not-a-uuid"

	// Checking record category_id
	val := -25.0
	_, err = ctrl.CreateCheckingRecord(ctx, owner.ID, chk.ID, models.CheckingRecordCreateRequest{
		Value: &val, DateSent: "2026-01-10", Entity: "Market", CategoryID: &badID,
	})
	assertInvalidIDError(t, err, "CreateCheckingRecord malformed category_id")

	// Reconcile report record_ids
	startBal, endBal := 0.0, 0.0
	_, err = ctrl.CreateReconcileReport(ctx, owner.ID, chk.ID, models.ReconcileReportCreateRequest{
		ReportDate: "2026-01-31", StartingBalance: &startBal, EndingBalance: &endBal, RecordIDs: []string{badID},
	})
	assertInvalidIDError(t, err, "CreateReconcileReport malformed record_ids")

	// Account asset asset_id
	qty := 2.0
	_, err = ctrl.AddAccountAsset(ctx, owner.ID, astAcc.ID, models.AccountAssetAddRequest{
		AssetID: badID, Quantity: &qty, AssetDate: "2026-01-10",
	})
	assertInvalidIDError(t, err, "AddAccountAsset malformed asset_id")

	// GrantAccountAccess user_id
	_, err = ctrl.GrantAccountAccess(ctx, owner.ID, snapAcc.ID, badID, models.AccessLevelRead)
	assertInvalidIDError(t, err, "GrantAccountAccess malformed user_id")

	// Recurring transaction account_id
	amt := -100.0
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &badID, Amount: &amt, Frequency: "monthly", Entity: "Utility",
	})
	assertInvalidIDError(t, err, "CreateRecurringTransaction malformed account_id")

	// Perspective create & link UUID fields
	_, err = ctrl.CreatePerspective(ctx, owner.ID, models.PerspectiveCreateRequest{
		Name: "Invalid Accounts", AccountIDs: []string{badID},
	})
	assertInvalidIDError(t, err, "CreatePerspective malformed account_ids")

	_, err = ctrl.CreatePerspective(ctx, owner.ID, models.PerspectiveCreateRequest{
		Name: "Invalid Recurring", RecurringTransactionIDs: []string{badID},
	})
	assertInvalidIDError(t, err, "CreatePerspective malformed recurring_transaction_ids")

	persp, err := ctrl.CreatePerspective(ctx, owner.ID, models.PerspectiveCreateRequest{Name: "Valid Perspective"})
	if err != nil {
		t.Fatalf("CreatePerspective failed: %v", err)
	}
	assertInvalidIDError(t, ctrl.LinkPerspectiveAccount(ctx, owner.ID, persp.ID, badID), "LinkPerspectiveAccount malformed account_id")
	assertInvalidIDError(t, ctrl.LinkPerspectiveRecurringTransaction(ctx, owner.ID, persp.ID, badID), "LinkPerspectiveRecurringTransaction malformed recurring_transaction_id")
	_, err = ctrl.GrantPerspectiveAccess(ctx, owner.ID, persp.ID, badID, models.AccessLevelRead)
	assertInvalidIDError(t, err, "GrantPerspectiveAccess malformed user_id")
}
