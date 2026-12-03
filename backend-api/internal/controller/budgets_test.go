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

	// Unsupported budget_type rejected
	_, err = ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Ledger", Description: "Future", BudgetType: "ledger", DailySpendLimit: 50,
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
