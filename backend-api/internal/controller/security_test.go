package controller_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
)

func assertSecAppStatus(t *testing.T, err error, expected int, label string) {
	t.Helper()
	var appErr *controller.AppError
	if !errors.As(err, &appErr) || appErr.Status != expected {
		t.Fatalf("%s: expected HTTP %d, got %v", label, expected, err)
	}
}

func TestCheckingRecord_ReadOnlyUserBlockedOnMutations(t *testing.T) {
	ctrl, _ := setupController()
	ctx := context.Background()

	owner, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "chk_owner", Email: "chk_owner@example.com", Password: "ValidPassword123!",
	})
	reader, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "chk_reader", Email: "chk_reader@example.com", Password: "ValidPassword123!",
	})
	acc, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Household Checking", Type: "checking", Description: "Shared checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	v100 := -100.0
	rec, err := ctrl.CreateCheckingRecord(ctx, owner.ID, acc.ID, models.CheckingRecordCreateRequest{
		Value: &v100, DateSent: "2026-11-01", Entity: "Corner Grocery",
	})
	if err != nil {
		t.Fatalf("CreateCheckingRecord owner failed: %v", err)
	}
	if _, err := ctrl.GrantAccountAccess(ctx, owner.ID, acc.ID, reader.ID, models.AccessLevelRead); err != nil {
		t.Fatalf("GrantAccountAccess failed: %v", err)
	}

	// Read-only user CAN list and get
	if _, err := ctrl.ListCheckingRecords(ctx, reader.ID, acc.ID, nil, nil, nil); err != nil {
		t.Fatalf("reader should be able to list records: %v", err)
	}
	if _, err := ctrl.GetCheckingRecord(ctx, reader.ID, acc.ID, rec.ID); err != nil {
		t.Fatalf("reader should be able to get record: %v", err)
	}

	// Read-only user MUST receive 403 Forbidden on create, update, patch, delete
	v50 := -50.0
	_, err = ctrl.CreateCheckingRecord(ctx, reader.ID, acc.ID, models.CheckingRecordCreateRequest{
		Value: &v50, DateSent: "2026-11-02", Entity: "Supermarket",
	})
	assertSecAppStatus(t, err, http.StatusForbidden, "reader CreateCheckingRecord")

	_, err = ctrl.UpdateCheckingRecord(ctx, reader.ID, acc.ID, rec.ID, models.CheckingRecordUpdateRequest{
		Value: &v50, DateSent: "2026-11-01", Entity: "Supermarket",
	})
	assertSecAppStatus(t, err, http.StatusForbidden, "reader UpdateCheckingRecord")

	_, err = ctrl.PatchCheckingRecord(ctx, reader.ID, acc.ID, rec.ID, models.CheckingRecordPatchRequest{Value: &v50})
	assertSecAppStatus(t, err, http.StatusForbidden, "reader PatchCheckingRecord")

	err = ctrl.DeleteCheckingRecord(ctx, reader.ID, acc.ID, rec.ID)
	assertSecAppStatus(t, err, http.StatusForbidden, "reader DeleteCheckingRecord")
}

func TestPrivateAssetIDOR_BlockedAcrossStoresAndAccountAssets(t *testing.T) {
	ctrl, _ := setupController()
	ctx := context.Background()

	victim, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "asset_victim", Email: "victim@example.com", Password: "ValidPassword123!",
	})
	attacker, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "asset_other", Email: "other@example.com", Password: "ValidPassword123!",
	})

	privateAsset, err := ctrl.CreateAsset(ctx, victim.ID, models.AssetCreateRequest{
		Label: "Private Collectible", Description: "Confidential valuation",
	})
	if err != nil {
		t.Fatalf("CreateAsset failed: %v", err)
	}
	price := 999.0
	_, _ = ctrl.CreateAssetValue(ctx, victim.ID, privateAsset.ID, models.AssetValueCreateRequest{
		Value: &price, ValueDate: "2026-11-01",
	})

	attackerAcc, _ := ctrl.CreateAccount(ctx, attacker.ID, models.AccountCreationRequest{
		Name: "Other Asset Portfolio", Type: "asset", Description: "Other user portfolio",
	})
	qty := 1.0

	_, err = ctrl.AddAccountAsset(ctx, attacker.ID, attackerAcc.ID, models.AccountAssetAddRequest{
		AssetID: privateAsset.ID, Quantity: &qty,
	})
	assertSecAppStatus(t, err, http.StatusNotFound, "AddAccountAsset cross-user private asset")

	_, err = ctrl.CreateAssetStore(ctx, attacker.ID, attackerAcc.ID, models.CreateAssetStoreRequest{
		AssetID: privateAsset.ID, Label: "Copied Vault", Quantity: &qty,
	})
	assertSecAppStatus(t, err, http.StatusNotFound, "CreateAssetStore cross-user private asset")

	// Attacker also cannot swap an existing store's asset_id to victim's private asset
	ownAsset, _ := ctrl.CreateAsset(ctx, attacker.ID, models.AssetCreateRequest{Label: "Own Asset", Description: "Own"})
	ownStore, err := ctrl.CreateAssetStore(ctx, attacker.ID, attackerAcc.ID, models.CreateAssetStoreRequest{
		AssetID: ownAsset.ID, Label: "Own Vault",
	})
	if err != nil {
		t.Fatalf("CreateAssetStore own asset failed: %v", err)
	}
	_, err = ctrl.UpdateAssetStore(ctx, attacker.ID, attackerAcc.ID, ownStore.ID, models.UpdateAssetStoreRequest{
		Label: "Own Vault", AssetID: &privateAsset.ID,
	})
	assertSecAppStatus(t, err, http.StatusNotFound, "UpdateAssetStore cross-user private asset")
}

func TestPerspective_RevocationAndTransitiveReshareBlocked(t *testing.T) {
	ctrl, _ := setupController()
	ctx := context.Background()

	userB, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "persp_b", Email: "persp_b@example.com", Password: "ValidPassword123!",
	})
	userA, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "persp_a", Email: "persp_a@example.com", Password: "ValidPassword123!",
	})
	userC, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "persp_c", Email: "persp_c@example.com", Password: "ValidPassword123!",
	})

	// User B owns snapshot account X ($5000) and grants read-only access to User A
	accB, _ := ctrl.CreateAccount(ctx, userB.ID, models.AccountCreationRequest{
		Name: "B Savings Snapshot", Type: "snapshot", Description: "User B reserve",
	})
	val := 5000.0
	_, _ = ctrl.CreateAccountSnapshot(ctx, userB.ID, accB.ID, models.AccountSnapshotCreateRequest{
		Value: &val, SnapshotDate: "2026-11-01",
	})
	_, _ = ctrl.GrantAccountAccess(ctx, userB.ID, accB.ID, userA.ID, models.AccessLevelRead)

	// User A links User B's account into User A's perspective and shares the perspective with User C
	persp, err := ctrl.CreatePerspective(ctx, userA.ID, models.PerspectiveCreateRequest{
		Name: "A Aggregate", AccountIDs: []string{accB.ID},
	})
	if err != nil {
		t.Fatalf("CreatePerspective failed: %v", err)
	}
	_, _ = ctrl.GrantPerspectiveAccess(ctx, userA.ID, persp.ID, userC.ID, models.AccessLevelRead)

	// User A sees $5000 while access is active
	viewA, err := ctrl.GetPerspectiveView(ctx, userA.ID, persp.ID)
	if err != nil || viewA.CurrentTotalValue != 5000 {
		t.Fatalf("expected User A to see 5000 while access active, got %+v err=%v", viewA, err)
	}

	// User C has NO access to User B's account -> transitive re-sharing MUST NOT expose accB
	viewC, err := ctrl.GetPerspectiveView(ctx, userC.ID, persp.ID)
	if err != nil || viewC.CurrentTotalValue != 0 || len(viewC.Accounts) != 0 {
		t.Fatalf("expected User C blocked from transitive access to User B's account, got total=%.2f accs=%d err=%v", viewC.CurrentTotalValue, len(viewC.Accounts), err)
	}
	accsC, _ := ctrl.ListPerspectiveAccounts(ctx, userC.ID, persp.ID)
	if len(accsC) != 0 {
		t.Fatalf("expected 0 accounts in ListPerspectiveAccounts for User C, got %d", len(accsC))
	}

	// User B revokes User A's access -> User A MUST immediately stop seeing accB through Perspective
	if err := ctrl.RevokeAccountAccess(ctx, userB.ID, accB.ID, userA.ID); err != nil {
		t.Fatalf("RevokeAccountAccess failed: %v", err)
	}
	viewAAfter, err := ctrl.GetPerspectiveView(ctx, userA.ID, persp.ID)
	if err != nil || viewAAfter.CurrentTotalValue != 0 || len(viewAAfter.Accounts) != 0 {
		t.Fatalf("expected revoked account excluded from User A perspective, got total=%.2f accs=%d err=%v", viewAAfter.CurrentTotalValue, len(viewAAfter.Accounts), err)
	}

	// Shared editor cannot link their own recurring transaction to another owner's perspective (403)
	_, _ = ctrl.GrantPerspectiveAccess(ctx, userA.ID, persp.ID, userC.ID, models.AccessLevelEdit)
	amtC := -75.0
	rtC, err := ctrl.CreateRecurringTransaction(ctx, userC.ID, models.RecurringTransactionRequest{
		Amount: &amtC, Frequency: models.RecurringFrequencyMonthly, Entity: "C Utility",
	})
	if err != nil {
		t.Fatalf("CreateRecurringTransaction userC failed: %v", err)
	}
	assertSecAppStatus(t, ctrl.LinkPerspectiveRecurringTransaction(ctx, userC.ID, persp.ID, rtC.ID), http.StatusForbidden, "shared editor LinkPerspectiveRecurringTransaction")
}

func TestNonEnumerationAndTOTPReplayProtection(t *testing.T) {
	ctrl, _ := setupController()
	ctx := context.Background()

	owner, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "enum_owner", Email: "enum_owner@example.com", Password: "ValidPassword123!",
	})
	outsider, _ := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "enum_other", Email: "enum_other@example.com", Password: "ValidPassword123!",
	})
	chk, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Private Checking", Type: "checking", Description: "Private",
	})
	privAsset, _ := ctrl.CreateAsset(ctx, owner.ID, models.AssetCreateRequest{Label: "Private Asset", Description: "Secret"})
	privCat, _ := ctrl.CreateCategory(ctx, owner.ID, models.CategoryCreateRequest{Name: "Private Cat"})

	// Outsider probing wrong-type account endpoints must get 404 (not 400 INVALID_ACCOUNT_TYPE)
	_, err := ctrl.ListAccountSnapshots(ctx, outsider.ID, chk.ID, nil, nil)
	assertSecAppStatus(t, err, http.StatusNotFound, "outsider ListAccountSnapshots on checking account")
	_, err = ctrl.ListAssetStores(ctx, outsider.ID, chk.ID)
	assertSecAppStatus(t, err, http.StatusNotFound, "outsider ListAssetStores on checking account")

	// Outsider probing private asset/category/account access mutations must get 404 (not 403)
	assertSecAppStatus(t, ctrl.DeleteAsset(ctx, outsider.ID, privAsset.ID), http.StatusNotFound, "outsider DeleteAsset")
	assertSecAppStatus(t, ctrl.DeleteCategory(ctx, outsider.ID, privCat.ID), http.StatusNotFound, "outsider DeleteCategory")
	assertSecAppStatus(t, ctrl.DeleteAccount(ctx, outsider.ID, chk.ID), http.StatusNotFound, "outsider DeleteAccount")
	_, err = ctrl.GrantAccountAccess(ctx, outsider.ID, chk.ID, outsider.ID, models.AccessLevelAdmin)
	assertSecAppStatus(t, err, http.StatusNotFound, "outsider GrantAccountAccess")
	assertSecAppStatus(t, ctrl.RevokeAccountAccess(ctx, outsider.ID, chk.ID, owner.ID), http.StatusNotFound, "outsider RevokeAccountAccess")

	// TOTP replay protection blocks reusing the exact same code within the same 30s step when enabled
	ctrl.SetEnforceTOTPReplay(true)
	code, _ := auth.GenerateCode(owner.TOTPSecret, time.Now().Unix()/30)
	if _, err := ctrl.ExchangePasswordForToken(ctx, owner.Username, "ValidPassword123!", code); err != nil {
		t.Fatalf("first login with valid TOTP failed: %v", err)
	}
	_, err = ctrl.ExchangePasswordForToken(ctx, owner.Username, "ValidPassword123!", code)
	assertSecAppStatus(t, err, http.StatusUnauthorized, "replayed TOTP code on second login")
}
