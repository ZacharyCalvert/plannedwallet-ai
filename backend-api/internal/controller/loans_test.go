package controller_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func TestController_LoanCreatePatchAlertAndRecords(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctrl := controller.NewController(repo, nil)
	ctrl.SetClock(func() time.Time { return time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC) })
	ctx := context.Background()

	ownerID := uuid.New().String()
	readerID := uuid.New().String()
	editorID := uuid.New().String()
	outsiderID := uuid.New().String()
	_ = repo.CreateUser(ctx, &models.User{ID: ownerID, Username: "loan_owner", Email: "lo@example.com"})
	_ = repo.CreateUser(ctx, &models.User{ID: readerID, Username: "loan_reader", Email: "lr@example.com"})
	_ = repo.CreateUser(ctx, &models.User{ID: editorID, Username: "loan_editor", Email: "le@example.com"})
	_ = repo.CreateUser(ctx, &models.User{ID: outsiderID, Username: "loan_outsider", Email: "lx@example.com"})

	// Creating loan without loan_details fails
	_, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Missing Details Loan", Type: "loan", Description: "Auto loan",
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "MISSING_LOAN_DETAILS")

	// Creating non-loan with loan_details fails
	_, err = ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Bad Checking", Type: "checking", Description: "Checking",
		LoanDetails: &models.LoanDetailsRequest{StartDate: "2024-01-01", OriginalPrincipal: 1000},
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")

	// Tracking baseline date before start_date fails
	badTrackDate := "2022-01-01"
	badTrackPrin := 5000.0
	_, err = ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Bad Baseline", Type: "loan", Description: "Auto",
		LoanDetails: &models.LoanDetailsRequest{
			StartDate: "2023-06-01", OriginalPrincipal: 25000,
			TrackingStartDate: &badTrackDate, TrackingStartPrincipal: &badTrackPrin,
		},
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_DATE")

	// Create mid-term loan with alert_day=15 and tracking_start_principal (auto-defaults tracking_start_date to as_of_date)
	day15 := 15
	nowPrin := 12000.0
	loan, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Primary Auto Loan", Type: "loan", Description: "Vehicle financing",
		AlertDay: &day15, AsOfDate: "2026-12-04",
		LoanDetails: &models.LoanDetailsRequest{
			StartDate:              "2023-06-01",
			OriginalPrincipal:      25000,
			TrackingStartPrincipal: &nowPrin,
		},
	})
	if err != nil {
		t.Fatalf("CreateAccount loan failed: %v", err)
	}
	if loan.AlertOn == nil || *loan.AlertOn != "2026-12-15" || loan.LoanDetails == nil {
		t.Fatalf("unexpected loan alert/details: %+v", loan)
	}
	if loan.LoanDetails.TrackingStartDate == nil || *loan.LoanDetails.TrackingStartDate != "2026-12-04" || *loan.LoanDetails.TrackingStartPrincipal != 12000 {
		t.Fatalf("expected auto-defaulted tracking baseline, got %+v", loan.LoanDetails)
	}

	// Share read and edit access
	if _, err := ctrl.GrantAccountAccess(ctx, ownerID, loan.ID, readerID, models.AccessLevelRead); err != nil {
		t.Fatalf("grant read failed: %v", err)
	}
	if _, err := ctrl.GrantAccountAccess(ctx, ownerID, loan.ID, editorID, models.AccessLevelEdit); err != nil {
		t.Fatalf("grant edit failed: %v", err)
	}

	// Payment before loan start_date rejected
	_, err = ctrl.CreateLoanRecord(ctx, ownerID, loan.ID, models.LoanRecordRequest{
		PaymentDate: "2023-05-01", PaymentAmount: 500, PrincipalRemaining: 24500,
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_DATE")

	// Editor logs payment with advance_alert: true -> updates last_paid_date and advances alert_on to 2027-01-15
	createdRec, err := ctrl.CreateLoanRecord(ctx, editorID, loan.ID, models.LoanRecordRequest{
		PaymentDate: "2026-12-15", PaymentAmount: 500, PrincipalRemaining: 11560,
		Description: "December payment", AdvanceAlert: true,
	})
	if err != nil {
		t.Fatalf("CreateLoanRecord failed: %v", err)
	}
	if createdRec.Account.AlertOn == nil || *createdRec.Account.AlertOn != "2027-01-15" {
		t.Fatalf("expected alert_on advanced to 2027-01-15, got %+v", createdRec.Account.AlertOn)
	}
	if createdRec.Account.LoanDetails.LastPaidDate == nil || *createdRec.Account.LoanDetails.LastPaidDate != "2026-12-15" {
		t.Fatalf("expected last_paid_date=2026-12-15, got %+v", createdRec.Account.LoanDetails.LastPaidDate)
	}

	// MarkAccountAlertPaid on loan advances alert_on another month and updates last_paid_date
	paidAcc, err := ctrl.MarkAccountAlertPaid(ctx, ownerID, loan.ID, models.AccountAlertPaidRequest{AsOfDate: "2027-01-10"})
	if err != nil {
		t.Fatalf("MarkAccountAlertPaid on loan failed: %v", err)
	}
	if *paidAcc.AlertOn != "2027-02-15" || *paidAcc.LoanDetails.LastPaidDate != "2027-01-10" {
		t.Fatalf("unexpected alert/last_paid after MarkAccountAlertPaid: alert=%v lastPaid=%v", paidAcc.AlertOn, paidAcc.LoanDetails.LastPaidDate)
	}

	// Reader can list/get records, cannot mutate
	list, err := ctrl.ListLoanRecords(ctx, readerID, loan.ID, nil, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected reader to list 1 record, got %d err=%v", len(list), err)
	}
	_, err = ctrl.CreateLoanRecord(ctx, readerID, loan.ID, models.LoanRecordRequest{
		PaymentDate: "2027-01-15", PaymentAmount: 500, PrincipalRemaining: 11118,
	})
	assertAlertAppError(t, err, http.StatusForbidden, "FORBIDDEN")

	// Outsider gets 404 ACCOUNT_NOT_FOUND
	_, err = ctrl.ListLoanRecords(ctx, outsiderID, loan.ID, nil, nil)
	assertAlertAppError(t, err, http.StatusNotFound, "ACCOUNT_NOT_FOUND")

	// Patch clearing tracking baseline to null clears both columns
	patched, err := ctrl.PatchAccount(ctx, ownerID, loan.ID, models.AccountPatchRequest{
		LoanDetails: &models.LoanDetailsPatchRequest{
			TrackingStartPrincipal: models.NullableFloat64{Set: true, Value: nil},
		},
	})
	if err != nil {
		t.Fatalf("PatchAccount clearing baseline failed: %v", err)
	}
	if patched.LoanDetails.TrackingStartDate != nil || patched.LoanDetails.TrackingStartPrincipal != nil {
		t.Fatalf("expected tracking baseline cleared, got %+v", patched.LoanDetails)
	}

	// Perspectives accept loan accounts and report remaining principal as negative values
	p, err := ctrl.CreatePerspective(ctx, ownerID, models.PerspectiveCreateRequest{Name: "Net Worth"})
	if err != nil {
		t.Fatalf("CreatePerspective failed: %v", err)
	}
	if err := ctrl.LinkPerspectiveAccount(ctx, ownerID, p.ID, loan.ID); err != nil {
		t.Fatalf("LinkPerspectiveAccount for loan failed: %v", err)
	}
	view, err := ctrl.GetPerspectiveView(ctx, ownerID, p.ID)
	if err != nil {
		t.Fatalf("GetPerspectiveView failed: %v", err)
	}
	if view.CurrentTotalValue != -11560 {
		t.Fatalf("expected perspective current_total_value -11560, got %v", view.CurrentTotalValue)
	}
	if len(view.Trend) != 2 || view.Trend[0].TotalValue != -25000 || view.Trend[1].TotalValue != -11560 {
		t.Fatalf("unexpected loan perspective trend: %+v", view.Trend)
	}

	// Budgets still reject loan accounts
	_, err = ctrl.CreateBudget(ctx, ownerID, models.BudgetRequest{
		Name: "Spend", DailySpendLimit: 50, AccountIDs: []string{loan.ID},
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")

	// Checking & snapshot endpoints reject loan account
	neg500 := -500.0
	_, err = ctrl.CreateCheckingRecord(ctx, ownerID, loan.ID, models.CheckingRecordCreateRequest{
		Value: &neg500, DateSent: "2026-12-15", Entity: "Lender",
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")

	snapVal := 11560.0
	_, err = ctrl.CreateAccountSnapshot(ctx, ownerID, loan.ID, models.AccountSnapshotCreateRequest{
		Value: &snapVal, SnapshotDate: "2026-12-15",
	})
	assertAlertAppError(t, err, http.StatusBadRequest, "INVALID_ACCOUNT_TYPE")

	// Delete loan record succeeds
	if err := ctrl.DeleteLoanRecord(ctx, ownerID, loan.ID, createdRec.Record.ID); err != nil {
		t.Fatalf("DeleteLoanRecord failed: %v", err)
	}
}

func TestController_PerspectiveLoanNegativeTrendCombinedWithChecking(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctrl := controller.NewController(repo, nil)
	ctx := context.Background()

	ownerID := uuid.New().String()
	_ = repo.CreateUser(ctx, &models.User{ID: ownerID, Username: "p_loan_user", Email: "pl@example.com"})

	checking, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Everyday Checking", Type: "checking", Description: "Cash",
	})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	dep50k := 50000.0
	if _, err := ctrl.CreateCheckingRecord(ctx, ownerID, checking.ID, models.CheckingRecordCreateRequest{
		Value: &dep50k, DateSent: "2026-01-01", Entity: "Initial Deposit",
	}); err != nil {
		t.Fatalf("CreateCheckingRecord failed: %v", err)
	}

	trackDate := "2026-01-01"
	trackPrin := 20000.0
	loan, err := ctrl.CreateAccount(ctx, ownerID, models.AccountCreationRequest{
		Name: "Vehicle Loan", Type: "loan", Description: "Loan",
		LoanDetails: &models.LoanDetailsRequest{
			StartDate:              "2024-01-01",
			OriginalPrincipal:      30000,
			TrackingStartDate:      &trackDate,
			TrackingStartPrincipal: &trackPrin,
		},
	})
	if err != nil {
		t.Fatalf("CreateAccount loan failed: %v", err)
	}

	// Link both checking and loan at perspective creation (loan has no records yet -> uses tracking baseline)
	p, err := ctrl.CreatePerspective(ctx, ownerID, models.PerspectiveCreateRequest{
		Name: "Combined Net Worth", AccountIDs: []string{checking.ID, loan.ID},
	})
	if err != nil {
		t.Fatalf("CreatePerspective failed: %v", err)
	}
	viewBefore, err := ctrl.GetPerspectiveView(ctx, ownerID, p.ID)
	if err != nil {
		t.Fatalf("GetPerspectiveView before payment failed: %v", err)
	}
	if viewBefore.CurrentTotalValue != 30000 {
		t.Fatalf("expected 50000 - 20000 = 30000 before payment, got %v", viewBefore.CurrentTotalValue)
	}

	// Log loan payment reducing remaining principal to 19550 and checking outflow of -550
	if _, err := ctrl.CreateLoanRecord(ctx, ownerID, loan.ID, models.LoanRecordRequest{
		PaymentDate: "2026-02-01", PaymentAmount: 550, PrincipalRemaining: 19550,
	}); err != nil {
		t.Fatalf("CreateLoanRecord failed: %v", err)
	}
	out550 := -550.0
	if _, err := ctrl.CreateCheckingRecord(ctx, ownerID, checking.ID, models.CheckingRecordCreateRequest{
		Value: &out550, DateSent: "2026-02-01", Entity: "Loan Payment",
	}); err != nil {
		t.Fatalf("CreateCheckingRecord payment failed: %v", err)
	}

	viewAfter, err := ctrl.GetPerspectiveView(ctx, ownerID, p.ID)
	if err != nil {
		t.Fatalf("GetPerspectiveView after payment failed: %v", err)
	}
	// 49450 checking - 19550 remaining principal = 29900
	if viewAfter.CurrentTotalValue != 29900 {
		t.Fatalf("expected 29900 after payment, got %v", viewAfter.CurrentTotalValue)
	}
	if len(viewAfter.Trend) != 3 {
		t.Fatalf("expected 3 trend dates (2024-01-01, 2026-01-01, 2026-02-01), got %+v", viewAfter.Trend)
	}
	if viewAfter.Trend[0].TotalValue != -30000 || viewAfter.Trend[1].TotalValue != 30000 || viewAfter.Trend[2].TotalValue != 29900 {
		t.Fatalf("unexpected trend totals: %+v", viewAfter.Trend)
	}
	if viewAfter.Trend[2].AccountValues[loan.ID] != -19550 {
		t.Fatalf("expected loan account trend value -19550, got %v", viewAfter.Trend[2].AccountValues[loan.ID])
	}
}
