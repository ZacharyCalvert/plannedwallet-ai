package controller_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/plannedwallet/internal/models"
)

func TestRecurringTransfers_CheckingToSavingsAndSnapshot(t *testing.T) {
	ctrl, _, owner, snapAcc := setupSnapshotFlowCtrl(t, true)
	ctx := context.Background()

	chk, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Primary Checking", Type: "checking", Description: "Everyday checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	sav, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Emergency Savings", Type: "savings", Description: "Emergency reserve",
	})
	if err != nil {
		t.Fatalf("CreateAccount savings failed: %v", err)
	}

	// Feature 3: Checking -> Savings transfer bill creates deduction on checking + addition on savings
	amtSav := -500.0
	savBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID:         &chk.ID,
		TransferAccountID: &sav.ID,
		Amount:            &amtSav,
		Frequency:         "monthly",
		Name:              "Monthly Savings",
		Entity:            "Emergency Savings",
		Description:       "Automated reserve transfer",
	})
	if err != nil {
		t.Fatalf("CreateRecurringTransaction checking->savings failed: %v", err)
	}
	if savBill.TransferAccountID == nil || *savBill.TransferAccountID != sav.ID {
		t.Fatalf("expected transfer_account_id=%s, got %v", sav.ID, savBill.TransferAccountID)
	}

	applyDate := "2026-05-01"
	savApplied, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, savBill.ID, models.RecurringTransactionApplyRequest{
		Date: &applyDate,
	})
	if err != nil {
		t.Fatalf("ApplyRecurringTransactionToAccount checking->savings failed: %v", err)
	}
	if savApplied.Record.AccountID != chk.ID || savApplied.Record.Value != -500.0 {
		t.Fatalf("unexpected source record: %+v", savApplied.Record)
	}
	if savApplied.TransferRecord == nil || savApplied.TransferRecord.AccountID != sav.ID || savApplied.TransferRecord.Value != 500.0 {
		t.Fatalf("unexpected transfer record: %+v", savApplied.TransferRecord)
	}
	if savApplied.TransferSnapshotFlow != nil {
		t.Fatalf("expected nil TransferSnapshotFlow for savings transfer")
	}

	savRecords, err := ctrl.ListCheckingRecords(ctx, owner.ID, sav.ID, nil, nil, nil)
	if err != nil || len(savRecords) != 1 || savRecords[0].Value != 500.0 {
		t.Fatalf("expected 1 +500 savings record, got %+v (%v)", savRecords, err)
	}

	// Feature 2: Checking -> Snapshot transfer bill creates deduction on checking + money-in flow on snapshot
	amtSnap := -1000.0
	snapBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID:         &chk.ID,
		TransferAccountID: &snapAcc.ID,
		Amount:            &amtSnap,
		Frequency:         "monthly",
		Name:              "Portfolio Funding",
		Entity:            "Trading Portfolio",
		Description:       "Monthly investment funding",
	})
	if err != nil {
		t.Fatalf("CreateRecurringTransaction checking->snapshot failed: %v", err)
	}

	snapApplied, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, snapBill.ID, models.RecurringTransactionApplyRequest{
		Date: &applyDate,
	})
	if err != nil {
		t.Fatalf("ApplyRecurringTransactionToAccount checking->snapshot failed: %v", err)
	}
	if snapApplied.Record.AccountID != chk.ID || snapApplied.Record.Value != -1000.0 {
		t.Fatalf("unexpected source record: %+v", snapApplied.Record)
	}
	if snapApplied.TransferRecord != nil {
		t.Fatalf("expected nil TransferRecord for snapshot transfer")
	}
	if snapApplied.TransferSnapshotFlow == nil || snapApplied.TransferSnapshotFlow.AccountID != snapAcc.ID || snapApplied.TransferSnapshotFlow.Amount != 1000.0 {
		t.Fatalf("unexpected transfer snapshot flow: %+v", snapApplied.TransferSnapshotFlow)
	}

	flows, err := ctrl.ListAccountSnapshotFlows(ctx, owner.ID, snapAcc.ID, nil, nil)
	if err != nil || len(flows) != 1 || flows[0].Amount != 1000.0 || flows[0].FlowDate != applyDate {
		t.Fatalf("expected 1 +1000 snapshot flow, got %+v (%v)", flows, err)
	}

	// Checking -> Asset transfer bill creates deduction on checking + money-in flow on asset account
	astAcc, err := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Digital Asset Portfolio", Type: "asset", Description: "Asset holdings",
	})
	if err != nil {
		t.Fatalf("CreateAccount asset failed: %v", err)
	}
	amtAst := -750.0
	astBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID:         &chk.ID,
		TransferAccountID: &astAcc.ID,
		Amount:            &amtAst,
		Frequency:         "monthly",
		Name:              "Asset Funding",
		Entity:            "Digital Asset Portfolio",
		Description:       "Monthly asset allocation",
	})
	if err != nil {
		t.Fatalf("CreateRecurringTransaction checking->asset failed: %v", err)
	}
	astApplied, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, astBill.ID, models.RecurringTransactionApplyRequest{
		Date: &applyDate,
	})
	if err != nil {
		t.Fatalf("ApplyRecurringTransactionToAccount checking->asset failed: %v", err)
	}
	if astApplied.Record.Value != -750.0 || astApplied.TransferRecord != nil {
		t.Fatalf("unexpected source/transfer record for asset transfer: %+v", astApplied)
	}
	if astApplied.TransferSnapshotFlow == nil || astApplied.TransferSnapshotFlow.AccountID != astAcc.ID || astApplied.TransferSnapshotFlow.Amount != 750.0 {
		t.Fatalf("unexpected asset transfer flow: %+v", astApplied.TransferSnapshotFlow)
	}
	astFlows, err := ctrl.ListAccountSnapshotFlows(ctx, owner.ID, astAcc.ID, nil, nil)
	if err != nil || len(astFlows) != 1 || astFlows[0].Amount != 750.0 {
		t.Fatalf("expected 1 +750 asset flow, got %+v (%v)", astFlows, err)
	}
}

func TestRecurringTransfers_ValidationAndPremiumGating(t *testing.T) {
	ctrl, _, owner, snapAcc := setupSnapshotFlowCtrl(t, false) // basic non-subscriber
	ctx := context.Background()

	chk, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Checking", Type: "checking", Description: "Checking",
	})
	sav, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Savings", Type: "savings", Description: "Savings",
	})
	ast, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Bullion Vault", Type: "asset", Description: "Assets",
	})

	// Basic user CAN create & apply a standard (non-transfer) bill deduction
	neg := -250.0
	stdBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: &neg, Frequency: "monthly", Entity: "Electric Utility",
	})
	if err != nil {
		t.Fatalf("expected basic user to create standard bill, got %v", err)
	}
	applyDate := "2026-06-01"
	stdApplied, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, stdBill.ID, models.RecurringTransactionApplyRequest{
		Date: &applyDate,
	})
	if err != nil || stdApplied.Record.Value != -250.0 || stdApplied.TransferRecord != nil || stdApplied.TransferSnapshotFlow != nil {
		t.Fatalf("expected basic user standard bill apply to succeed, got %+v (%v)", stdApplied, err)
	}

	// Basic user CANNOT create ANY transfer bill (savings, snapshot, or asset) -> 403 PREMIUM_REQUIRED
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &sav.ID, Amount: &neg, Frequency: "monthly", Entity: "Savings",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &snapAcc.ID, Amount: &neg, Frequency: "monthly", Entity: "Snapshot",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &ast.ID, Amount: &neg, Frequency: "monthly", Entity: "Asset",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	// Enable subscription to test structural validations (income, missing source, self-transfer, malformed UUID)
	ctrl.SetSubscriberAlwaysOn(true)

	// Reject positive income with transfer_account_id
	pos := 250.0
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &sav.ID, Amount: &pos, Frequency: "monthly", Entity: "Income",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	// Reject transfer_account_id without source account_id
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		TransferAccountID: &sav.ID, Amount: &neg, Frequency: "monthly", Entity: "Savings",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	// Reject same source & destination account
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &chk.ID, Amount: &neg, Frequency: "monthly", Entity: "Self",
	})
	assertAppErrorStatus(t, err, http.StatusBadRequest)

	// Reject malformed UUID
	bad := "not-a-uuid"
	_, err = ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &bad, Amount: &neg, Frequency: "monthly", Entity: "Bad",
	})
	assertInvalidIDError(t, err, "CreateRecurringTransaction malformed transfer_account_id")
}

func TestRecurringTransfers_LapsedSubscriberGracefulApply(t *testing.T) {
	ctrl, _, owner, snapAcc := setupSnapshotFlowCtrl(t, true) // start as premium subscriber
	ctx := context.Background()

	chk, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Primary Checking", Type: "checking", Description: "Checking",
	})
	sav, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Emergency Savings", Type: "savings", Description: "Savings",
	})
	ast, _ := ctrl.CreateAccount(ctx, owner.ID, models.AccountCreationRequest{
		Name: "Digital Asset Portfolio", Type: "asset", Description: "Assets",
	})

	// 1. As a premium subscriber, configure transfer bills to savings, snapshot, and asset accounts
	amtSav, amtSnap, amtAst := -400.0, -600.0, -300.0
	savBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &sav.ID, Amount: &amtSav, Frequency: "monthly", Entity: "Emergency Savings",
	})
	if err != nil {
		t.Fatalf("create savBill failed: %v", err)
	}
	snapBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &snapAcc.ID, Amount: &amtSnap, Frequency: "monthly", Entity: "Trading Portfolio",
	})
	if err != nil {
		t.Fatalf("create snapBill failed: %v", err)
	}
	astBill, err := ctrl.CreateRecurringTransaction(ctx, owner.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &ast.ID, Amount: &amtAst, Frequency: "monthly", Entity: "Digital Asset Portfolio",
	})
	if err != nil {
		t.Fatalf("create astBill failed: %v", err)
	}

	// 2. User lapses into a basic (non-subscribed) user
	ctrl.SetSubscriberAlwaysOn(false)

	// Applying all 3 bills STILL creates checking deductions and skips destination legs cleanly
	applyDate := "2026-08-01"
	for _, tc := range []struct {
		id  string
		amt float64
	}{
		{savBill.ID, -400.0},
		{snapBill.ID, -600.0},
		{astBill.ID, -300.0},
	} {
		applied, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, tc.id, models.RecurringTransactionApplyRequest{
			Date: &applyDate,
		})
		if err != nil {
			t.Fatalf("expected lapsed apply for %s to succeed on source account, got %v", tc.id, err)
		}
		if applied.Record.AccountID != chk.ID || applied.Record.Value != tc.amt {
			t.Fatalf("unexpected source deduction for %s: %+v", tc.id, applied.Record)
		}
		if applied.TransferRecord != nil || applied.TransferSnapshotFlow != nil {
			t.Fatalf("expected destination transfer skipped while lapsed, got %+v", applied)
		}
	}

	// Verify checking received all 3 deductions, savings received 0 additions
	chkRecs, _ := ctrl.ListCheckingRecords(ctx, owner.ID, chk.ID, nil, nil, nil)
	if len(chkRecs) != 3 {
		t.Fatalf("expected 3 checking deductions while lapsed, got %d", len(chkRecs))
	}
	savRecs, _ := ctrl.ListCheckingRecords(ctx, owner.ID, sav.ID, nil, nil, nil)
	if len(savRecs) != 0 {
		t.Fatalf("expected 0 savings additions while lapsed, got %d", len(savRecs))
	}

	// Lapsed user can update unrelated fields (or Mark Paid) preserving existing transfer_account_id
	updatedAmt := -425.0
	if _, err := ctrl.UpdateRecurringTransaction(ctx, owner.ID, savBill.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &sav.ID, Amount: &updatedAmt, Frequency: "monthly", Entity: "Emergency Savings",
	}); err != nil {
		t.Fatalf("expected lapsed update preserving existing transfer link to succeed, got %v", err)
	}

	// Lapsed user CANNOT switch transfer_account_id to a different destination
	_, err = ctrl.UpdateRecurringTransaction(ctx, owner.ID, savBill.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &snapAcc.ID, Amount: &updatedAmt, Frequency: "monthly", Entity: "Emergency Savings",
	})
	assertAppErrorStatus(t, err, http.StatusForbidden)

	// 3. Re-subscribing immediately restores full destination transfers on the saved bills
	ctrl.SetSubscriberAlwaysOn(true)
	renewDate := "2026-09-01"
	renewed, err := ctrl.ApplyRecurringTransactionToAccount(ctx, owner.ID, snapBill.ID, models.RecurringTransactionApplyRequest{
		Date: &renewDate,
	})
	if err != nil || renewed.TransferSnapshotFlow == nil || renewed.TransferSnapshotFlow.Amount != 600.0 {
		t.Fatalf("expected destination transfer to resume after re-subscribing, got %+v (%v)", renewed, err)
	}
	flows, _ := ctrl.ListAccountSnapshotFlows(ctx, owner.ID, snapAcc.ID, nil, nil)
	if len(flows) != 1 || flows[0].FlowDate != renewDate {
		t.Fatalf("expected only the post-renewal flow (none while lapsed), got %+v", flows)
	}
}
