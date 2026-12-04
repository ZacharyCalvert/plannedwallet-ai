package controller_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/models"
)

func TestBudgets_CreateUpdateDeleteAndSharedReadAccounts(t *testing.T) {
	now := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	ctrl, repo, ownerID, readerID, otherID := setupAlertTestController(t, now)
	ctx := context.Background()

	// Owner creates checking + snapshot accounts; shares checking read-only with readerID
	chkAcc, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Everyday Checking", Type: "checking", Description: "Household checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	snapAcc, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Trading Portfolio", Type: "snapshot", Description: "Brokerage",
	})
	if err != nil {
		t.Fatalf("CreateAccount snapshot failed: %v", err)
	}
	if err := repo.GrantAccountAccess(ctx, &models.AccountAccess{
		ID: uuid.New().String(), AccountID: chkAcc.ID, UserID: readerID, AccessLevel: models.AccessLevelRead, CreatedAt: now,
	}); err != nil {
		t.Fatalf("GrantAccountAccess failed: %v", err)
	}

	// Non-budgetable account rejected
	_, err = ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Bad", Description: "Snapshot", DailySpendLimit: 50, AccountIDs: []string{snapAcc.ID},
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")

	// Invalid budget_type rejected
	_, err = ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Invalid", Description: "Unknown", BudgetType: "envelope", DailySpendLimit: 50,
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_BUDGET_TYPE")

	// Reader can create their own Budget by Spend referencing shared read-only checking account
	housingCatID := "00000000-0000-4000-8000-000000000001"
	groceriesCatID := "00000000-0000-4000-8000-000000000003"
	budget, err := ctrl.CreateBudget(ctx, readerID, models.BudgetRequest{
		Name:                "Daily Discretionary",
		Description:         "Tracks spend excluding housing",
		DailySpendLimit:     50,
		AccountIDs:          []string{chkAcc.ID, chkAcc.ID},
		ExcludedCategoryIDs: []string{housingCatID},
	})
	if err != nil {
		t.Fatalf("CreateBudget failed: %v", err)
	}
	if len(budget.AccountIDs) != 1 || len(budget.ExcludedCategoryIDs) != 1 {
		t.Fatalf("expected deduplicated links, got %+v", budget)
	}

	// Update excluded categories & daily limit (with optional empty description)
	updated, err := ctrl.UpdateBudget(ctx, readerID, budget.ID, models.BudgetRequest{
		Name:                "Updated Discretionary",
		DailySpendLimit:     65,
		AccountIDs:          []string{chkAcc.ID},
		ExcludedCategoryIDs: []string{housingCatID, groceriesCatID},
	})
	if err != nil {
		t.Fatalf("UpdateBudget failed: %v", err)
	}
	if updated.DailySpendLimit != 65 || len(updated.ExcludedCategoryIDs) != 2 || updated.Description != "" {
		t.Fatalf("unexpected UpdateBudget result: %+v", updated)
	}

	// Non-owner cannot view, update, or delete
	_, err = ctrl.GetBudget(ctx, otherID, budget.ID)
	assertAlertAppError(t, err, http.StatusNotFound, "BUDGET_NOT_FOUND")
	err = ctrl.DeleteBudget(ctx, otherID, budget.ID)
	assertAlertAppError(t, err, http.StatusNotFound, "BUDGET_NOT_FOUND")

	// Owner deletes budget cleanly
	if err := ctrl.DeleteBudget(ctx, readerID, budget.ID); err != nil {
		t.Fatalf("DeleteBudget failed: %v", err)
	}
	_, err = ctrl.GetBudget(ctx, readerID, budget.ID)
	assertAlertAppError(t, err, http.StatusNotFound, "BUDGET_NOT_FOUND")
}

func TestBudgets_LedgerBudgetAndEntriesCRUD(t *testing.T) {
	now := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)
	ctrl, _, ownerID, _, otherID := setupAlertTestController(t, now)
	ctx := context.Background()

	chk, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Everyday Checking", Type: "checking", Description: "Checking",
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// Spend budget rejects ledger entry operations
	spendBudget, err := ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Spend Only", DailySpendLimit: 40, AccountIDs: []string{chk.ID},
	})
	if err != nil {
		t.Fatalf("CreateBudget spend failed: %v", err)
	}
	if spendBudget.StartDate != nil {
		t.Fatalf("expected nil start_date on spend budget, got %v", *spendBudget.StartDate)
	}
	_, err = ctrl.CreateBudgetLedgerEntry(ctx, ownerID, spendBudget.ID, models.BudgetLedgerEntryRequest{
		Amount: -10, EntryDate: "2026-04-15", Entity: "Coffee",
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_BUDGET_TYPE")

	// Ledger budget requires/sets start_date and supports independent mutable entries
	startDate := "2026-04-01"
	debtCatID := "00000000-0000-4000-8000-000000000007"
	ledgerBudget, err := ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Ledger Budget", BudgetType: "ledger", DailySpendLimit: 60, StartDate: &startDate,
		AccountIDs: []string{chk.ID}, ExcludedCategoryIDs: []string{debtCatID},
	})
	if err != nil {
		t.Fatalf("CreateBudget ledger failed: %v", err)
	}
	if ledgerBudget.StartDate == nil || *ledgerBudget.StartDate != "2026-04-01" {
		t.Fatalf("expected start_date=2026-04-01, got %v", ledgerBudget.StartDate)
	}

	// Excluded category cannot be attached to ledger entry
	_, err = ctrl.CreateBudgetLedgerEntry(ctx, ownerID, ledgerBudget.ID, models.BudgetLedgerEntryRequest{
		SourceAccountID: &chk.ID, CategoryID: &debtCatID, Amount: -12.00, EntryDate: "2026-04-15", Entity: "Card",
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "EXCLUDED_CATEGORY")

	entry, err := ctrl.CreateBudgetLedgerEntry(ctx, ownerID, ledgerBudget.ID, models.BudgetLedgerEntryRequest{
		SourceAccountID: &chk.ID, Amount: -22.50, EntryDate: "2026-04-15", Entity: "Corner Market #10482", Description: "Order 987654",
	})
	if err != nil {
		t.Fatalf("CreateBudgetLedgerEntry failed: %v", err)
	}
	if entry.SourceAccountID == nil || *entry.SourceAccountID != chk.ID {
		t.Fatalf("expected source_account_id=%s, got %v", chk.ID, entry.SourceAccountID)
	}

	// Mutating ledger entry succeeds and does not touch account records
	updatedEntry, err := ctrl.UpdateBudgetLedgerEntry(ctx, ownerID, ledgerBudget.ID, entry.ID, models.BudgetLedgerEntryRequest{
		SourceAccountID: &chk.ID, Amount: -15.00, EntryDate: "2026-04-15", Entity: "Corner Market", Description: "Adjusted",
	})
	if err != nil || updatedEntry.Amount != -15.00 {
		t.Fatalf("UpdateBudgetLedgerEntry failed: %+v err=%v", updatedEntry, err)
	}

	// Non-owner rejected
	_, err = ctrl.ListBudgetLedgerEntries(ctx, otherID, ledgerBudget.ID)
	assertAlertAppError(t, err, http.StatusNotFound, "BUDGET_NOT_FOUND")

	// Deleting source account leaves ledger budget & entry intact with source_account_id=nil
	if err := ctrl.DeleteAccount(ctx, ownerID, chk.ID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	entries, err := ctrl.ListBudgetLedgerEntries(ctx, ownerID, ledgerBudget.ID)
	if err != nil || len(entries) != 1 || entries[0].SourceAccountID != nil {
		t.Fatalf("expected preserved entry with nil source_account_id, got %+v err=%v", entries, err)
	}
}
