package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func TestMemoryRepo_LoanDetailsAndRecordsCRUDAndCascade(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	trackDate := "2026-12-01"
	trackPrincipal := 12000.0
	lastPaid := "2026-11-15"
	acc := &models.Account{
		ID:          "loan-acc-1",
		AdminID:     "u-loan-1",
		Name:        "Primary Auto Loan",
		Type:        "loan",
		Description: "Vehicle financing",
		LoanDetails: &models.LoanDetails{
			AccountID:              "loan-acc-1",
			StartDate:              "2023-06-01",
			OriginalPrincipal:      25000.0,
			TrackingStartDate:      &trackDate,
			TrackingStartPrincipal: &trackPrincipal,
			LastPaidDate:           &lastPaid,
			CreatedAt:              now,
			UpdatedAt:              now,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	gotAcc, err := repo.GetAccountByID(ctx, acc.ID)
	if err != nil || gotAcc.LoanDetails == nil || gotAcc.LoanDetails.OriginalPrincipal != 25000.0 || *gotAcc.LoanDetails.TrackingStartPrincipal != 12000.0 {
		t.Fatalf("expected hydrated loan details on GetAccountByID, got %+v err=%v", gotAcc, err)
	}

	listed, err := repo.ListAccountsByUserID(ctx, acc.AdminID)
	if err != nil || len(listed) != 1 || listed[0].LoanDetails == nil || *listed[0].LoanDetails.LastPaidDate != "2026-11-15" {
		t.Fatalf("expected hydrated loan details on ListAccountsByUserID, got %+v err=%v", listed, err)
	}

	// Create out-of-order records and verify chronological listing + date range filter
	r2 := &models.LoanRecord{
		ID: "lr-2", AccountID: acc.ID, PaymentDate: "2027-01-15",
		PaymentAmount: 500, PrincipalRemaining: 11118, Description: "Jan payment",
		CreatedAt: now.Add(time.Minute), UpdatedAt: now.Add(time.Minute),
	}
	r1 := &models.LoanRecord{
		ID: "lr-1", AccountID: acc.ID, PaymentDate: "2026-12-15",
		PaymentAmount: 500, PrincipalRemaining: 11560, Description: "Dec payment",
		CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateLoanRecord(ctx, r2)
	_ = repo.CreateLoanRecord(ctx, r1)

	allRecs, err := repo.ListLoanRecords(ctx, acc.ID, nil, nil)
	if err != nil || len(allRecs) != 2 || allRecs[0].ID != "lr-1" || allRecs[1].ID != "lr-2" {
		t.Fatalf("expected chronological loan records [lr-1, lr-2], got %+v err=%v", allRecs, err)
	}

	startFilter := "2027-01-01"
	filtered, err := repo.ListLoanRecords(ctx, acc.ID, &startFilter, nil)
	if err != nil || len(filtered) != 1 || filtered[0].ID != "lr-2" {
		t.Fatalf("expected 1 filtered loan record, got %+v err=%v", filtered, err)
	}

	r1.PrincipalRemaining = 11550
	if err := repo.UpdateLoanRecord(ctx, r1); err != nil {
		t.Fatalf("UpdateLoanRecord failed: %v", err)
	}
	gotR1, err := repo.GetLoanRecordByID(ctx, acc.ID, "lr-1")
	if err != nil || gotR1.PrincipalRemaining != 11550 {
		t.Fatalf("expected updated PrincipalRemaining 11550, got %+v err=%v", gotR1, err)
	}

	if err := repo.DeleteLoanRecord(ctx, acc.ID, "lr-1"); err != nil {
		t.Fatalf("DeleteLoanRecord failed: %v", err)
	}
	if _, err := repo.GetLoanRecordByID(ctx, acc.ID, "lr-1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after DeleteLoanRecord, got %v", err)
	}

	// Deleting account cascades loan details and remaining loan records
	if err := repo.DeleteAccount(ctx, acc.ID, acc.AdminID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	if _, err := repo.GetLoanDetails(ctx, acc.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected loan details deleted on account delete, got %v", err)
	}
	if _, err := repo.GetLoanRecordByID(ctx, acc.ID, "lr-2"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected loan record deleted on account delete, got %v", err)
	}
}
