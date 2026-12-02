package controller_test

import (
	"context"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
)

func TestBudget_AutoAndCustomCreationRules(t *testing.T) {
	ctrl, _, u1, _ := setupRecurringTestController(t)
	ctx := context.Background()
	ctrl.SetClock(func() time.Time { return time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC) })

	chk, err := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Primary Checking", Type: "checking", Description: "Checking"})
	if err != nil {
		t.Fatalf("create checking failed: %v", err)
	}
	snap, err := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Brokerage Snapshot", Type: "snapshot", Description: "Snapshot"})
	if err != nil {
		t.Fatalf("create snapshot failed: %v", err)
	}
	bill, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(-3650.0), Frequency: models.RecurringFrequencyYearly, Entity: "Rent Utility",
	})
	if err != nil {
		t.Fatalf("create bill failed: %v", err)
	}
	inc, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(7300.0), Frequency: models.RecurringFrequencyYearly, Entity: "Employer Payroll",
	})
	if err != nil {
		t.Fatalf("create income failed: %v", err)
	}

	// Auto mode with bills >= income must return 400 BUDGET_EXCEEDS_INCOME
	_, err = ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Deficit Budget", AccountIDs: []string{chk.ID}, RecurringTransactionIDs: []string{bill.ID},
	})
	if appErr, ok := err.(*controller.AppError); !ok || appErr.Status != http.StatusBadRequest || appErr.Code != "BUDGET_EXCEEDS_INCOME" {
		t.Fatalf("expected 400 BUDGET_EXCEEDS_INCOME, got %v", err)
	}

	// Non-transactional account must be rejected with 400 INVALID_ACCOUNT_TYPE
	_, err = ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Snapshot Budget", CustomDailySpend: floatPtr(50), AccountIDs: []string{snap.ID},
	})
	if appErr, ok := err.(*controller.AppError); !ok || appErr.Status != http.StatusBadRequest || appErr.Code != "INVALID_ACCOUNT_TYPE" {
		t.Fatalf("expected 400 INVALID_ACCOUNT_TYPE, got %v", err)
	}

	// Explicit custom daily limit with ZERO income succeeds (e.g., living off savings)
	sabbatical, err := ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Savings Runway", CustomDailySpend: floatPtr(80.0), AccountIDs: []string{chk.ID},
	})
	if err != nil || sabbatical.DailySpendLimit != 80.0 || sabbatical.DailyIncome != 0 {
		t.Fatalf("expected zero-income custom budget at $80/day, got %+v err=%v", sabbatical, err)
	}

	// Auto mode with income ($20/day) > bills ($10/day) -> $10/day limit
	autoB, err := ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Household Spending", AccountIDs: []string{chk.ID}, RecurringTransactionIDs: []string{inc.ID, bill.ID},
	})
	if err != nil || autoB.DailyIncome != 20.0 || autoB.DailyBills != 10.0 || autoB.DailySpendLimit != 10.0 {
		t.Fatalf("unexpected auto budget rates: %+v err=%v", autoB, err)
	}
}

func TestBudgetView_SymmetricBillsTransfersAndRefunds(t *testing.T) {
	ctrl, _, u1, _ := setupRecurringTestController(t)
	ctx := context.Background()
	ctrl.SetClock(func() time.Time { return time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC) })

	chk, _ := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Primary Checking", Type: "checking", Description: "Checking"})
	cc, _ := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Everyday Credit Card", Type: "credit card", Description: "Credit card"})

	bill, _ := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(-150.0), Frequency: models.RecurringFrequencyMonthly, Entity: "Electric Utility",
	})
	inc, _ := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(36500.0), Frequency: models.RecurringFrequencyYearly, Entity: "Employer Payroll",
	})
	bud, err := ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Household", StartDate: "2026-11-10", CustomDailySpend: floatPtr(50.0),
		AccountIDs: []string{chk.ID, cc.ID}, RecurringTransactionIDs: []string{bill.ID, inc.ID},
	})
	if err != nil {
		t.Fatalf("CreateBudget failed: %v", err)
	}

	// Day 1 (Nov 10): Grocery spend -$40 on CC + paired internal transfer (-$500 checking Nov 10 / +$500 CC Nov 12 -> excluded!)
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, cc.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-40), DateSent: "2026-11-10", Entity: "Corner Grocery"})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, chk.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-500), DateSent: "2026-11-10", Entity: "Card Payment"})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, cc.ID, models.CheckingRecordCreateRequest{Value: floatPtr(500), DateSent: "2026-11-12", Entity: "Payment Received"})

	// Day 2 (Nov 11): Linked variable bill -$180 (budgeted -$150 => +$30 overage) + manually excluded -$200 => net spend $30
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, chk.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-180), DateSent: "2026-11-11", Entity: "Electric Utility", RecurringTransactionID: &bill.ID})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, chk.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-200), DateSent: "2026-11-11", Entity: "Manual Transfer", ExcludeFromBudget: boolPtr(true)})

	// Day 3 (Nov 12): Linked variable bill -$110 (budgeted -$150 => -$40 symmetric credit) + linked income +$2000 (0) + unlinked spend -$100 => net spend $60 (daily fail)
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, chk.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-110), DateSent: "2026-11-12", Entity: "Electric Utility", RecurringTransactionID: &bill.ID})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, chk.ID, models.CheckingRecordCreateRequest{Value: floatPtr(2000), DateSent: "2026-11-12", Entity: "Employer Payroll", RecurringTransactionID: &inc.ID})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, cc.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-100), DateSent: "2026-11-12", Entity: "Hardware Store"})

	// Day 4 (Nov 13): Unlinked merchant refund +$25 + coffee -$10 => net spend -$15 (variance +$65)
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, cc.ID, models.CheckingRecordCreateRequest{Value: floatPtr(25), DateSent: "2026-11-13", Entity: "Hardware Return"})
	_, _ = ctrl.CreateCheckingRecord(ctx, u1, cc.ID, models.CheckingRecordCreateRequest{Value: floatPtr(-10), DateSent: "2026-11-13", Entity: "Coffee Shop"})

	view, err := ctrl.GetBudgetView(ctx, u1, bud.ID)
	if err != nil {
		t.Fatalf("GetBudgetView failed: %v", err)
	}
	if len(view.DailyPoints) != 4 {
		t.Fatalf("expected 4 daily points, got %d", len(view.DailyPoints))
	}
	wantSpend := []float64{40, 30, 60, -15}
	for i, want := range wantSpend {
		if math.Abs(view.DailyPoints[i].Spend-want) > 0.01 {
			t.Errorf("day %d (%s): expected spend %.2f, got %.2f", i, view.DailyPoints[i].Date, want, view.DailyPoints[i].Spend)
		}
	}
	// Daily limit $50/day -> variances: +10, +20, -10, +65 => cumulative: 10, 30, 20, 85
	if view.DaysUnderDaily != 3 || view.DaysFailedDaily != 1 {
		t.Errorf("expected daily under=3 failed=1, got under=%d failed=%d", view.DaysUnderDaily, view.DaysFailedDaily)
	}
	if view.DaysUnderCumulative != 4 || view.DaysFailedCumulative != 0 {
		t.Errorf("expected cumulative under=4 failed=0, got under=%d failed=%d", view.DaysUnderCumulative, view.DaysFailedCumulative)
	}
	if math.Abs(view.TotalVariance-85.0) > 0.01 {
		t.Errorf("expected total_variance=85.00, got %.2f", view.TotalVariance)
	}

	// Explicit client-local as_of_date equal to start_date returns strictly 1 day (even when server UTC date is ahead)
	sameDayView, err := ctrl.GetBudgetView(ctx, u1, bud.ID, "2026-11-10")
	if err != nil {
		t.Fatalf("GetBudgetView with as_of_date failed: %v", err)
	}
	if sameDayView.TotalDays != 1 || len(sameDayView.DailyPoints) != 1 || sameDayView.DailyPoints[0].Date != "2026-11-10" {
		t.Fatalf("expected strictly 1 day for same-day as_of_date, got total_days=%d points=%+v", sameDayView.TotalDays, sameDayView.DailyPoints)
	}
	if _, err := ctrl.GetBudgetView(ctx, u1, bud.ID, "invalid-date"); err == nil {
		t.Fatalf("expected 400 error for invalid as_of_date")
	}

	// Internal transfer pair where debit is on as_of_date (Nov 10) and credit is dated +2 days AFTER as_of_date (Nov 12) must still exclude the debit!
	if sameDayView.DailyPoints[0].Spend != 40.0 {
		t.Fatalf("expected -$500 debit on Nov 10 to be excluded by +$500 credit on Nov 12 even when as_of_date=Nov 10, got spend=%.2f", sameDayView.DailyPoints[0].Spend)
	}
}

func TestBudget_HistoryTransitionsRecurringSyncAndApply(t *testing.T) {
	ctrl, _, u1, _ := setupRecurringTestController(t)
	ctrl.SetSubscriberAlwaysOn(true)
	ctx := context.Background()
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	ctrl.SetClock(func() time.Time { return now })

	chk, _ := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Primary Checking", Type: "checking", Description: "Checking"})
	sav, _ := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Reserve Savings", Type: "savings", Description: "Savings"})

	bill, _ := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(-3650.0), Frequency: models.RecurringFrequencyYearly, Entity: "Insurance",
	})
	inc, _ := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(10950.0), Frequency: models.RecurringFrequencyYearly, Entity: "Employer Payroll",
	})
	bud, err := ctrl.CreateBudget(ctx, u1, models.BudgetCreateRequest{
		Name: "Auto Budget", AccountIDs: []string{chk.ID}, RecurringTransactionIDs: []string{inc.ID, bill.ID},
	})
	if err != nil {
		t.Fatalf("CreateBudget failed: %v", err)
	}

	// Move clock forward 3 days and update recurring bill -> should close prior history period on Nov 12 and open Nov 13
	now = time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	_, err = ctrl.UpdateRecurringTransaction(ctx, u1, bill.ID, models.RecurringTransactionRequest{
		AccountID: &chk.ID, Amount: floatPtr(-7300.0), Frequency: models.RecurringFrequencyYearly, Entity: "Insurance",
	})
	if err != nil {
		t.Fatalf("UpdateRecurringTransaction failed: %v", err)
	}
	view, err := ctrl.GetBudgetView(ctx, u1, bud.ID)
	if err != nil {
		t.Fatalf("GetBudgetView failed: %v", err)
	}
	if len(view.History) != 2 {
		t.Fatalf("expected 2 history periods, got %d: %+v", len(view.History), view.History)
	}
	if view.History[0].DailySpendLimit != 20.0 || view.History[0].EndDate == nil || *view.History[0].EndDate != "2026-11-12" {
		t.Fatalf("unexpected closed period: %+v", view.History[0])
	}
	if view.History[1].StartDate != "2026-11-13" || view.History[1].EndDate != nil || view.History[1].DailySpendLimit != 10.0 {
		t.Fatalf("unexpected active period: %+v", view.History[1])
	}

	// Applying a recurring bill populates recurring_transaction_id; applying a recurring transfer bill also sets exclude_from_budget=true
	appliedBill, err := ctrl.ApplyRecurringTransactionToAccount(ctx, u1, bill.ID, models.RecurringTransactionApplyRequest{})
	if err != nil || appliedBill.Record.RecurringTransactionID == nil || *appliedBill.Record.RecurringTransactionID != bill.ID || appliedBill.Record.ExcludeFromBudget {
		t.Fatalf("unexpected applied bill record: %+v err=%v", appliedBill, err)
	}
	xferBill, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		AccountID: &chk.ID, TransferAccountID: &sav.ID, Amount: floatPtr(-250.0), Frequency: models.RecurringFrequencyMonthly, Entity: "Savings Transfer",
	})
	if err != nil {
		t.Fatalf("create transfer bill failed: %v", err)
	}
	appliedXfer, err := ctrl.ApplyRecurringTransactionToAccount(ctx, u1, xferBill.ID, models.RecurringTransactionApplyRequest{})
	if err != nil || !appliedXfer.Record.ExcludeFromBudget || appliedXfer.TransferRecord == nil || !appliedXfer.TransferRecord.ExcludeFromBudget {
		t.Fatalf("expected both transfer legs to have ExcludeFromBudget=true, got %+v err=%v", appliedXfer, err)
	}

	// Deleting linked income does NOT auto-delete budget and persists fallback custom_daily_spend so subsequent metadata-only UpdateBudget succeeds without splitting history
	if err := ctrl.DeleteRecurringTransaction(ctx, u1, inc.ID); err != nil {
		t.Fatalf("DeleteRecurringTransaction failed: %v", err)
	}
	stillThere, err := ctrl.GetBudget(ctx, u1, bud.ID)
	if err != nil || stillThere.ID != bud.ID || stillThere.CustomDailySpend == nil || *stillThere.CustomDailySpend != 10.0 {
		t.Fatalf("expected budget to transition to CustomDailySpend=10.0 after income deletion, got %+v err=%v", stillThere, err)
	}

	// Advance clock by 2 days and perform a metadata-only rename: must NOT create a duplicate budget_history row
	histBeforeRename, _ := ctrl.GetBudgetView(ctx, u1, bud.ID)
	now = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	renamed, err := ctrl.UpdateBudget(ctx, u1, bud.ID, models.BudgetUpdateRequest{
		Name: "Renamed Budget", Description: "Same limit", CustomDailySpend: stillThere.CustomDailySpend,
	})
	if err != nil || renamed.Name != "Renamed Budget" {
		t.Fatalf("expected metadata-only UpdateBudget to succeed, got %+v err=%v", renamed, err)
	}
	histAfterRename, _ := ctrl.GetBudgetView(ctx, u1, bud.ID)
	if len(histAfterRename.History) != len(histBeforeRename.History) {
		t.Fatalf("expected metadata-only rename not to split budget_history: before=%d after=%d", len(histBeforeRename.History), len(histAfterRename.History))
	}

	// Pinning a budget via PatchUserSettings succeeds
	pinned := []models.PinnedBalanceRef{{Kind: "budget", ID: bud.ID}}
	settings, err := ctrl.PatchUserSettings(ctx, u1, "rtowner", models.PatchUserSettingsRequest{PinnedBalances: &pinned})
	if err != nil || len(settings.Settings.PinnedBalances) != 1 || settings.Settings.PinnedBalances[0].Kind != "budget" {
		t.Fatalf("expected budget pin to succeed, got %+v err=%v", settings, err)
	}
}
