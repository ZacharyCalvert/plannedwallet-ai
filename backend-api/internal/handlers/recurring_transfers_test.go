package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plannedwallet/internal/models"
)

func TestRecurringTransfersAPI_SavingsAndSnapshot(t *testing.T) {
	r := setupSnapshotFlowRouter(true)
	token := registerAndGetToken(t, r, "transfer_api_u", "transfer_api@example.com", "Password123!")

	chkID := createAccount(t, r, token, "Everyday Checking", "checking", "Primary checking")
	savID := createAccount(t, r, token, "Emergency Savings", "savings", "Reserve savings")
	snapID := createAccount(t, r, token, "Brokerage Snapshot", "snapshot", "Trading account")
	astID := createAccount(t, r, token, "Digital Asset Portfolio", "asset", "Asset portfolio")

	// 1. Create & apply Checking -> Savings transfer
	amtSav := -300.0
	createSavBody, _ := json.Marshal(models.RecurringTransactionRequest{
		AccountID: &chkID, TransferAccountID: &savID, Amount: &amtSav,
		Frequency: "monthly", Name: "Savings Xfer", Entity: "Emergency Savings",
	})
	reqSav := newTestRequest(http.MethodPost, "/api/v1/recurring-transactions", bytes.NewReader(createSavBody))
	reqSav.Header.Set("Content-Type", "application/json")
	reqSav.Header.Set("Authorization", "Bearer "+token)
	wSav := httptest.NewRecorder()
	r.ServeHTTP(wSav, reqSav)
	if wSav.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating savings transfer, got %d: %s", wSav.Code, wSav.Body.String())
	}
	var savBill models.RecurringTransactionResponse
	_ = json.Unmarshal(wSav.Body.Bytes(), &savBill)

	applyDate := "2026-06-01"
	applyBody, _ := json.Marshal(models.RecurringTransactionApplyRequest{Date: &applyDate})
	reqApplySav := newTestRequest(http.MethodPost, fmt.Sprintf("/api/v1/recurring-transactions/%s/apply", savBill.ID), bytes.NewReader(applyBody))
	reqApplySav.Header.Set("Content-Type", "application/json")
	reqApplySav.Header.Set("Authorization", "Bearer "+token)
	wApplySav := httptest.NewRecorder()
	r.ServeHTTP(wApplySav, reqApplySav)
	if wApplySav.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying savings transfer, got %d: %s", wApplySav.Code, wApplySav.Body.String())
	}
	var appliedSav models.RecurringTransactionApplyResponse
	_ = json.Unmarshal(wApplySav.Body.Bytes(), &appliedSav)
	if appliedSav.Record.Value != -300.0 || appliedSav.TransferRecord == nil || appliedSav.TransferRecord.Value != 300.0 {
		t.Fatalf("unexpected savings apply response: %+v", appliedSav)
	}

	// 2. Create & apply Checking -> Snapshot transfer
	amtSnap := -750.0
	createSnapBody, _ := json.Marshal(models.RecurringTransactionRequest{
		AccountID: &chkID, TransferAccountID: &snapID, Amount: &amtSnap,
		Frequency: "monthly", Name: "Portfolio Fund", Entity: "Brokerage Snapshot",
	})
	reqSnap := newTestRequest(http.MethodPost, "/api/v1/recurring-transactions", bytes.NewReader(createSnapBody))
	reqSnap.Header.Set("Content-Type", "application/json")
	reqSnap.Header.Set("Authorization", "Bearer "+token)
	wSnap := httptest.NewRecorder()
	r.ServeHTTP(wSnap, reqSnap)
	if wSnap.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating snapshot transfer, got %d: %s", wSnap.Code, wSnap.Body.String())
	}
	var snapBill models.RecurringTransactionResponse
	_ = json.Unmarshal(wSnap.Body.Bytes(), &snapBill)

	reqApplySnap := newTestRequest(http.MethodPost, fmt.Sprintf("/api/v1/recurring-transactions/%s/apply", snapBill.ID), bytes.NewReader(applyBody))
	reqApplySnap.Header.Set("Content-Type", "application/json")
	reqApplySnap.Header.Set("Authorization", "Bearer "+token)
	wApplySnap := httptest.NewRecorder()
	r.ServeHTTP(wApplySnap, reqApplySnap)
	if wApplySnap.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying snapshot transfer, got %d: %s", wApplySnap.Code, wApplySnap.Body.String())
	}
	var appliedSnap models.RecurringTransactionApplyResponse
	_ = json.Unmarshal(wApplySnap.Body.Bytes(), &appliedSnap)
	if appliedSnap.Record.Value != -750.0 || appliedSnap.TransferSnapshotFlow == nil || appliedSnap.TransferSnapshotFlow.Amount != 750.0 {
		t.Fatalf("unexpected snapshot apply response: %+v", appliedSnap)
	}

	// 3. Create & apply Checking -> Asset transfer
	amtAst := -425.0
	createAstBody, _ := json.Marshal(models.RecurringTransactionRequest{
		AccountID: &chkID, TransferAccountID: &astID, Amount: &amtAst,
		Frequency: "monthly", Name: "Asset Fund", Entity: "Digital Asset Portfolio",
	})
	reqAst := newTestRequest(http.MethodPost, "/api/v1/recurring-transactions", bytes.NewReader(createAstBody))
	reqAst.Header.Set("Content-Type", "application/json")
	reqAst.Header.Set("Authorization", "Bearer "+token)
	wAst := httptest.NewRecorder()
	r.ServeHTTP(wAst, reqAst)
	if wAst.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating asset transfer, got %d: %s", wAst.Code, wAst.Body.String())
	}
	var astBill models.RecurringTransactionResponse
	_ = json.Unmarshal(wAst.Body.Bytes(), &astBill)

	reqApplyAst := newTestRequest(http.MethodPost, fmt.Sprintf("/api/v1/recurring-transactions/%s/apply", astBill.ID), bytes.NewReader(applyBody))
	reqApplyAst.Header.Set("Content-Type", "application/json")
	reqApplyAst.Header.Set("Authorization", "Bearer "+token)
	wApplyAst := httptest.NewRecorder()
	r.ServeHTTP(wApplyAst, reqApplyAst)
	if wApplyAst.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying asset transfer, got %d: %s", wApplyAst.Code, wApplyAst.Body.String())
	}
	var appliedAst models.RecurringTransactionApplyResponse
	_ = json.Unmarshal(wApplyAst.Body.Bytes(), &appliedAst)
	if appliedAst.Record.Value != -425.0 || appliedAst.TransferSnapshotFlow == nil || appliedAst.TransferSnapshotFlow.AccountID != astID || appliedAst.TransferSnapshotFlow.Amount != 425.0 {
		t.Fatalf("unexpected asset apply response: %+v", appliedAst)
	}
}
