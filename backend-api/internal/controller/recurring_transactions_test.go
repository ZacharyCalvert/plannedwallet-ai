package controller_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func intPtr(v int) *int           { return &v }
func boolPtr(v bool) *bool        { return &v }
func floatPtr(v float64) *float64 { return &v }
func strPtr(v string) *string     { return &v }

func setupRecurringTestController(t *testing.T) (*controller.Controller, *repository.MemoryRepository, string, string) {
	t.Helper()
	repo := repository.NewMemoryRepository()
	authSvc := auth.NewService("test-secret-key", 3600)
	ctrl := controller.NewController(repo, authSvc)

	ctx := context.Background()
	r1, err := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "rtowner", Email: "rtowner@example.com", Password: "SecurePassword123!",
	})
	if err != nil {
		t.Fatalf("RegisterUser 1 failed: %v", err)
	}
	r2, err := ctrl.RegisterUser(ctx, models.UserRegistrationRequest{
		Username: "rtother", Email: "rtother@example.com", Password: "SecurePassword123!",
	})
	if err != nil {
		t.Fatalf("RegisterUser 2 failed: %v", err)
	}
	return ctrl, repo, r1.ID, r2.ID
}

func TestRecurringScheduleAndFrequencyValidation(t *testing.T) {
	ctrl, _, u1, _ := setupRecurringTestController(t)
	ctx := context.Background()

	validCases := []struct {
		name   string
		amount float64
		freq   string
		sch    *models.RecurringSchedule
	}{
		{"null schedule monthly bill", -50.00, models.RecurringFrequencyMonthly, nil},
		{"null schedule weekly income", 500.00, models.RecurringFrequencyWeekly, nil},
		{"null schedule yearly", -120.00, models.RecurringFrequencyYearly, nil},
		{"weekly Friday", -40.00, models.RecurringFrequencyWeekly, &models.RecurringSchedule{Type: "weekday", Scope: "week", Weekday: "Friday"}},
		{"bi-monthly 1st and 15th", 2500.00, models.RecurringFrequencyBiMonthly, &models.RecurringSchedule{Type: "first_fifteenth", Scope: "bi-monthly"}},
		{"bi-monthly 15th and last", 2500.00, models.RecurringFrequencyBiMonthly, &models.RecurringSchedule{Type: "fifteenth_last", Scope: "bi-monthly"}},
		{"monthly 3rd Thursday", -150.00, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(3), Weekday: "thursday"}},
		{"monthly 1st Monday", -1200.00, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(1), Weekday: "Monday"}},
		{"monthly 1st of month", -95.00, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtr(1)}},
		{"yearly 1st of year", -500.00, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "day_of_period", Scope: "year", Day: intPtr(1)}},
		{"yearly 1st Sunday of year", -320.00, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "nth_weekday", Scope: "year", Nth: intPtr(1), Weekday: "sunday"}},
		{"yearly month_day Apr 14", 1000.00, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(4), Day: intPtr(14)}},
	}

	for _, tc := range validCases {
		res, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
			Amount: floatPtr(tc.amount), Frequency: tc.freq, Schedule: tc.sch, Entity: tc.name,
		})
		if err != nil {
			t.Errorf("%s: expected valid schedule, got error: %v", tc.name, err)
		} else if res.Frequency != tc.freq || res.Amount != tc.amount {
			t.Errorf("%s: unexpected result %+v", tc.name, res)
		}
	}

	invalidCases := []struct {
		name   string
		amount float64
		freq   string
		sch    *models.RecurringSchedule
	}{
		{"zero amount", 0, models.RecurringFrequencyMonthly, nil},
		{"invalid frequency", -50, "daily", nil},
		{"bi-monthly wrong scope", 2500, models.RecurringFrequencyBiMonthly, &models.RecurringSchedule{Type: "first_fifteenth", Scope: "month"}},
		{"bi-monthly wrong type", 2500, models.RecurringFrequencyBiMonthly, &models.RecurringSchedule{Type: "day_of_period", Scope: "bi-monthly"}},
		{"1st Sunday of month on yearly", -50, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(1), Weekday: "sunday"}},
		{"1st of year on monthly", -50, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "day_of_period", Scope: "year", Day: intPtr(1)}},
		{"monthly day 32", -50, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtr(32)}},
		{"yearly day 367", -50, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "day_of_period", Scope: "year", Day: intPtr(367)}},
		{"yearly Feb 30", -50, models.RecurringFrequencyYearly, &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(2), Day: intPtr(30)}},
		{"monthly 6th weekday", -50, models.RecurringFrequencyMonthly, &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(6), Weekday: "tuesday"}},
		{"invalid weekday", -50, models.RecurringFrequencyWeekly, &models.RecurringSchedule{Type: "weekday", Scope: "week", Weekday: "funday"}},
	}

	for _, tc := range invalidCases {
		_, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
			Amount: floatPtr(tc.amount), Frequency: tc.freq, Schedule: tc.sch, Entity: tc.name,
		})
		if appErr, ok := err.(*controller.AppError); !ok || appErr.Status != http.StatusBadRequest {
			t.Errorf("%s: expected 400 AppError, got %v", tc.name, err)
		}
	}

	for _, badInterval := range []int{0, -1, -6} {
		_, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
			Amount: floatPtr(-50.00), Frequency: models.RecurringFrequencyMonthly, Interval: intPtr(badInterval), Entity: "Bad Interval",
		})
		if appErr, ok := err.(*controller.AppError); !ok || appErr.Status != http.StatusBadRequest {
			t.Errorf("interval %d: expected 400 AppError, got %v", badInterval, err)
		}
	}
}

func TestComputeRecurringDueInfo_SchedulesAndIntervals(t *testing.T) {
	refToday := time.Date(2026, time.November, 17, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		rt             models.RecurringTransaction
		expectedDue    string
		expectedStatus string
	}{
		{
			name: "15th of the month advances from Nov 15 to Dec 15",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-11-15"),
				Schedule: &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtr(15)},
			},
			expectedDue: "2026-12-15", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "last of the month day 31 clamps Mar 31 to Apr 30",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-03-31"),
				Schedule: &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtr(31)},
			},
			expectedDue: "2026-04-30", expectedStatus: models.RecurringStatusOverdue,
		},
		{
			name: "every 6 months without schedule from Nov 16 2026 yields May 16 2027",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyMonthly, Interval: 6, LastDateApplied: strPtr("2026-11-16"),
			},
			expectedDue: "2027-05-16", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "every 1st of the year advances Jan 1 2026 to Jan 1 2027",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyYearly, LastDateApplied: strPtr("2026-01-01"),
				Schedule: &models.RecurringSchedule{Type: "day_of_period", Scope: "year", Day: intPtr(1)},
			},
			expectedDue: "2027-01-01", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "April 14th every year advances Apr 14 2026 to Apr 14 2027",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyYearly, LastDateApplied: strPtr("2026-04-14"),
				Schedule: &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(4), Day: intPtr(14)},
			},
			expectedDue: "2027-04-14", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "first Monday of month after Nov 2 goes to Dec 7 scheduled",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-11-02"),
				Schedule: &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(1), Weekday: "monday"},
			},
			expectedDue: "2026-12-07", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "Last Monday of the month from Oct 26 2026 yields Nov 30 2026",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-10-26"),
				Schedule: &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtr(-1), Weekday: "monday"},
			},
			expectedDue: "2026-11-30", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "November 1st every year advances Nov 1 2026 to Nov 1 2027",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyYearly, LastDateApplied: strPtr("2026-11-01"),
				Schedule: &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(11), Day: intPtr(1)},
			},
			expectedDue: "2027-11-01", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "bi-monthly 1st and 15th after Nov 1 yields Nov 15",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyBiMonthly, LastDateApplied: strPtr("2026-11-01"),
				Schedule: &models.RecurringSchedule{Type: "first_fifteenth", Scope: "bi-monthly"},
			},
			expectedDue: "2026-11-15", expectedStatus: models.RecurringStatusOverdue,
		},
		{
			name: "bi-monthly 1st and 15th after Nov 15 yields Dec 1",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyBiMonthly, LastDateApplied: strPtr("2026-11-15"),
				Schedule: &models.RecurringSchedule{Type: "first_fifteenth", Scope: "bi-monthly"},
			},
			expectedDue: "2026-12-01", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "bi-monthly 15th and last after Nov 15 yields Nov 30",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyBiMonthly, LastDateApplied: strPtr("2026-11-15"),
				Schedule: &models.RecurringSchedule{Type: "fifteenth_last", Scope: "bi-monthly"},
			},
			expectedDue: "2026-11-30", expectedStatus: models.RecurringStatusScheduled,
		},
		{
			name: "bi-monthly 15th and last in non-leap Feb yields Feb 28",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyBiMonthly, LastDateApplied: strPtr("2026-02-15"),
				Schedule: &models.RecurringSchedule{Type: "fifteenth_last", Scope: "bi-monthly"},
			},
			expectedDue: "2026-02-28", expectedStatus: models.RecurringStatusOverdue,
		},
		{
			name: "bi-monthly 15th and last after Nov 30 yields Dec 15",
			rt: models.RecurringTransaction{
				Frequency: models.RecurringFrequencyBiMonthly, LastDateApplied: strPtr("2026-11-30"),
				Schedule: &models.RecurringSchedule{Type: "fifteenth_last", Scope: "bi-monthly"},
			},
			expectedDue: "2026-12-15", expectedStatus: models.RecurringStatusScheduled,
		},
	}

	for _, tc := range tests {
		due, status, _ := controller.ComputeRecurringDueInfo(&tc.rt, refToday)
		if due == nil || *due != tc.expectedDue || status != tc.expectedStatus {
			t.Errorf("%s: got due=%v status=%s, want due=%s status=%s", tc.name, due, status, tc.expectedDue, tc.expectedStatus)
		}
	}
}

func TestRecurringAccountCategoryNameAndApply(t *testing.T) {
	ctrl, _, u1, u2 := setupRecurringTestController(t)
	ctx := context.Background()

	chk, err := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Checking", Type: "checking", Description: "Checking account"})
	if err != nil {
		t.Fatalf("CreateAccount checking failed: %v", err)
	}
	snap, err := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Brokerage", Type: "snapshot", Description: "Snapshot account"})
	if err != nil {
		t.Fatalf("CreateAccount snapshot failed: %v", err)
	}
	cat1, err := ctrl.CreateCategory(ctx, u1, models.CategoryCreateRequest{Name: "Electric Bill Cat"})
	if err != nil {
		t.Fatalf("CreateCategory 1 failed: %v", err)
	}
	cat2, err := ctrl.CreateCategory(ctx, u2, models.CategoryCreateRequest{Name: "Private Other Cat"})
	if err != nil {
		t.Fatalf("CreateCategory 2 failed: %v", err)
	}

	// Category without account fails, snapshot fails, other user's category fails
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-75), Frequency: models.RecurringFrequencyMonthly, Entity: "Electric Co", CategoryID: &cat1.ID,
	}); err == nil {
		t.Fatal("expected error linking category without account")
	}
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-75), Frequency: models.RecurringFrequencyMonthly, Entity: "Electric Co", AccountID: &snap.ID,
	}); err == nil {
		t.Fatal("expected error linking recurring transaction to snapshot account")
	}
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-75), Frequency: models.RecurringFrequencyMonthly, Entity: "Electric Co", AccountID: &chk.ID, CategoryID: &cat2.ID,
	}); err == nil {
		t.Fatal("expected error using another user's private category")
	}

	// Short name must be strictly under 20 chars
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-45), Frequency: models.RecurringFrequencyMonthly, Name: "1234567890123456789", Entity: "Water Utility",
	}); err != nil {
		t.Fatalf("expected 19-char name to succeed, got %v", err)
	}
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-45), Frequency: models.RecurringFrequencyMonthly, Name: "12345678901234567890", Entity: "Water Utility",
	}); err == nil {
		t.Fatal("expected 20-char name to be rejected")
	}

	// Negative bill + Positive income stored and applied through unified API
	bill, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-110.25), Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-10-01"),
		AccountID: &chk.ID, CategoryID: &cat1.ID, Name: "Electric", Entity: "Electric Utility", Description: "Power service", Reminder: boolPtr(true),
	})
	if err != nil || bill.Name != "Electric" {
		t.Fatalf("CreateRecurringTransaction bill failed: %+v err=%v", bill, err)
	}
	income, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(2500.00), Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-10-01"),
		AccountID: &chk.ID, Name: "Paycheck", Entity: "Employer Payroll", Description: "Direct deposit", Reminder: boolPtr(true),
	})
	if err != nil || income.Name != "Paycheck" {
		t.Fatalf("CreateRecurringTransaction income failed: %+v err=%v", income, err)
	}

	if _, err := ctrl.GetRecurringTransaction(ctx, u2, bill.ID); err != controller.ErrRecurringTransactionNotFound {
		t.Fatalf("expected ErrRecurringTransactionNotFound for non-owner user, got %v", err)
	}

	applyBill, err := ctrl.ApplyRecurringTransactionToAccount(ctx, u1, bill.ID, models.RecurringTransactionApplyRequest{Date: strPtr("2026-11-17")})
	if err != nil || applyBill.Record.Value != -110.25 || applyBill.Record.Entity != "Electric Utility" {
		t.Fatalf("unexpected apply bill result: %+v err=%v", applyBill, err)
	}
	applyInc, err := ctrl.ApplyRecurringTransactionToAccount(ctx, u1, income.ID, models.RecurringTransactionApplyRequest{Date: strPtr("2026-11-17")})
	if err != nil || applyInc.Record.Value != 2500.00 || applyInc.Record.Entity != "Employer Payroll" {
		t.Fatalf("unexpected apply income result: %+v err=%v", applyInc, err)
	}

	// Category deletion clears category_id; account deletion clears account_id and category_id
	if err := ctrl.DeleteCategory(ctx, u1, cat1.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
	afterCatDel, err := ctrl.GetRecurringTransaction(ctx, u1, bill.ID)
	if err != nil || afterCatDel.CategoryID != nil || afterCatDel.AccountID == nil {
		t.Fatalf("expected CategoryID=nil and AccountID kept, got %+v err=%v", afterCatDel, err)
	}
	if err := ctrl.DeleteAccount(ctx, u1, chk.ID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	afterAccDel, err := ctrl.GetRecurringTransaction(ctx, u1, bill.ID)
	if err != nil || afterAccDel.AccountID != nil || afterAccDel.CategoryID != nil {
		t.Fatalf("expected AccountID=nil and CategoryID=nil, got %+v err=%v", afterAccDel, err)
	}
}

func TestRecurringNotifyDaysValidationAndDueWindow(t *testing.T) {
	ctrl, _, u1, _ := setupRecurringTestController(t)
	ctx := context.Background()

	invalidCases := []struct {
		name       string
		reminder   *bool
		notifyDays *int
	}{
		{"negative notify_days", boolPtr(true), intPtr(-1)},
		{"zero notify_days", boolPtr(true), intPtr(0)},
		{"over 90 notify_days", boolPtr(true), intPtr(91)},
		{"reminder false with positive notify_days", boolPtr(false), intPtr(7)},
		{"reminder omitted false with positive notify_days", nil, intPtr(5)},
	}
	for _, tc := range invalidCases {
		_, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
			Amount: floatPtr(-50), Frequency: models.RecurringFrequencyMonthly,
			Entity: "Utility Co", Reminder: tc.reminder, NotifyDays: tc.notifyDays,
		})
		if err == nil {
			t.Errorf("%s: expected 400 validation error, got nil", tc.name)
		}
	}

	refToday := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	rt14 := models.RecurringTransaction{
		Frequency: models.RecurringFrequencyMonthly, LastDateApplied: strPtr("2026-10-27"),
		Reminder: true, NotifyDays: intPtr(14),
	}
	if _, status, days := controller.ComputeRecurringDueInfo(&rt14, refToday); status != models.RecurringStatusUpcoming || days == nil || *days != 10 {
		t.Fatalf("expected custom 14d window to mark 10d due as upcoming, got status=%s days=%v", status, days)
	}

	weekly3 := models.RecurringTransaction{Frequency: models.RecurringFrequencyWeekly, LastDateApplied: strPtr("2026-11-13"), Reminder: true}
	if _, status, _ := controller.ComputeRecurringDueInfo(&weekly3, refToday); status != models.RecurringStatusScheduled {
		t.Fatalf("expected weekly 3d out with null notify_days to be scheduled, got %s", status)
	}
	yearly25 := models.RecurringTransaction{Frequency: models.RecurringFrequencyYearly, LastDateApplied: strPtr("2025-12-12"), Reminder: true}
	if _, status, _ := controller.ComputeRecurringDueInfo(&yearly25, refToday); status != models.RecurringStatusUpcoming {
		t.Fatalf("expected yearly 25d out with null notify_days to be upcoming, got %s", status)
	}

	created, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-95), Frequency: models.RecurringFrequencyYearly,
		Entity: "Annual Club Dues", Reminder: boolPtr(true), NotifyDays: intPtr(90),
	})
	if err != nil || created.NotifyDays == nil || *created.NotifyDays != 90 {
		t.Fatalf("expected notify_days=90 persisted, got %+v err=%v", created, err)
	}
	updated, err := ctrl.UpdateRecurringTransaction(ctx, u1, created.ID, models.RecurringTransactionRequest{
		Amount: floatPtr(-95), Frequency: models.RecurringFrequencyYearly,
		Entity: "Annual Club Dues", Reminder: boolPtr(false), NotifyDays: nil,
	})
	if err != nil || updated.Reminder || updated.NotifyDays != nil {
		t.Fatalf("expected update clearing reminder and notify_days to succeed, got %+v err=%v", updated, err)
	}
}

func TestEarmarkCalculationRulesAndPerspectivePrivacy(t *testing.T) {
	ctrl, repo, u1, u2 := setupRecurringTestController(t)
	ctx := context.Background()

	// 1. Earmark rejected on positive income
	if _, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(1500), Frequency: models.RecurringFrequencyMonthly,
		Entity: "Employer Payroll", Earmark: boolPtr(true),
	}); err == nil {
		t.Fatal("expected error enabling earmark on positive income")
	}

	// 2. Property tax formula: 32 days before Jan 1 2027 (365-day year) => (365-32)/365 * 3650 = 3330.00
	refNov30 := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	jan1Tax := models.RecurringTransaction{
		Amount: -3650.00, Frequency: models.RecurringFrequencyYearly, Earmark: true,
		Schedule: &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(1), Day: intPtr(1)},
	}
	amtNov30 := controller.ComputeEarmarkAmountOnDate(&jan1Tax, refNov30, refNov30)
	if amtNov30 != 3330.00 {
		t.Fatalf("expected 3330.00 earmarked 32 days before Jan 1, got %.2f", amtNov30)
	}

	// Due today or overdue caps strictly at 100% (never > 100%)
	jan5 := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	overdueTax := models.RecurringTransaction{
		Amount: -3650.00, Frequency: models.RecurringFrequencyYearly, Earmark: true,
		LastDateApplied: strPtr("2025-01-01"),
		Schedule:        &models.RecurringSchedule{Type: "month_day", Scope: "year", Month: intPtr(1), Day: intPtr(1)},
	}
	if got := controller.ComputeEarmarkAmountOnDate(&overdueTax, jan5, jan5); got != 3650.00 {
		t.Fatalf("expected overdue earmark clamped to 3650.00, got %.2f", got)
	}

	// Unscheduled (no last_date_applied and no schedule) yields $0.00
	unsched := models.RecurringTransaction{Amount: -1200.00, Frequency: models.RecurringFrequencyYearly, Earmark: true}
	if got := controller.ComputeEarmarkAmountOnDate(&unsched, refNov30, refNov30); got != 0 {
		t.Fatalf("expected unscheduled bill earmark=0, got %.2f", got)
	}

	// 3. Unlinked earmarked bill + Snapshot account in Perspective (ShowEarmarks=true vs false)
	// Also test account-linked earmarked bill NOT added to Perspective is ignored in Perspective,
	// and shared user u2 does NOT see earmarks on Perspective.
	snap, err := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Reserve Snapshot", Type: "snapshot", Description: "Cash reserves"})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	today := time.Now().UTC().Format("2006-01-02")
	_, _ = ctrl.CreateAccountSnapshot(ctx, u1, snap.ID, models.AccountSnapshotCreateRequest{Value: floatPtr(10000), SnapshotDate: today})

	unlinkedBill, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-1000), Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: strPtr(time.Now().UTC().AddDate(0, 0, -45).Format("2006-01-02")),
		Entity:          "Annual Tax Reserve", Earmark: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("CreateRecurringTransaction unlinked bill failed: %v", err)
	}
	chk, _ := ctrl.CreateAccount(ctx, u1, models.AccountCreationRequest{Name: "Checking", Type: "checking", Description: "Checking"})
	_, _ = ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-500), Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: strPtr(time.Now().UTC().AddDate(0, 0, -45).Format("2006-01-02")),
		AccountID:       &chk.ID, Entity: "Unselected Account Bill", Earmark: boolPtr(true),
	})

	showEarmarks := true
	persp, err := ctrl.CreatePerspective(ctx, u1, models.PerspectiveCreateRequest{
		Name: "Snapshot + Unlinked Bill", AccountIDs: []string{snap.ID, chk.ID},
		RecurringTransactionIDs: []string{unlinkedBill.ID},
		Settings:                &models.PerspectiveSettingsInput{ShowEarmarks: &showEarmarks},
	})
	if err != nil {
		t.Fatalf("CreatePerspective failed: %v", err)
	}

	ownerView, err := ctrl.GetPerspectiveView(ctx, u1, persp.ID)
	if err != nil {
		t.Fatalf("GetPerspectiveView owner failed: %v", err)
	}
	// Only unlinkedBill (-1000, overdue => 100% = 1000 earmarked) applies, NOT chk's unselected -500 bill
	if ownerView.CurrentTotalValue != 9000 {
		t.Fatalf("expected owner CurrentTotalValue=9000 (10000 - 1000), got %.2f", ownerView.CurrentTotalValue)
	}

	// Grant read access to u2: shared user must NOT see owner earmark reductions or show_earmarks flag
	_ = repo
	if _, err := ctrl.GrantPerspectiveAccess(ctx, u1, persp.ID, u2, models.AccessLevelRead); err != nil {
		t.Fatalf("GrantPerspectiveAccess failed: %v", err)
	}
	sharedView, err := ctrl.GetPerspectiveView(ctx, u2, persp.ID)
	if err != nil {
		t.Fatalf("GetPerspectiveView shared user failed: %v", err)
	}
	if sharedView.CurrentTotalValue != 10000 {
		t.Fatalf("expected shared viewer CurrentTotalValue=10000 (owner-only earmarks), got %.2f", sharedView.CurrentTotalValue)
	}
	if sharedView.Settings.ShowEarmarks || sharedView.Perspective.Settings.ShowEarmarks {
		t.Fatalf("expected shared viewer ShowEarmarks=false, got view=%v persp=%v", sharedView.Settings.ShowEarmarks, sharedView.Perspective.Settings.ShowEarmarks)
	}
	if len(sharedView.RecurringTransactions) != 1 || sharedView.RecurringTransactions[0].Earmark || sharedView.RecurringTransactions[0].EarmarkedAmount != 0 {
		t.Fatalf("expected shared viewer recurring earmark fields stripped, got %+v", sharedView.RecurringTransactions)
	}
	sharedSettings, err := ctrl.GetPerspectiveSettings(ctx, u2, persp.ID)
	if err != nil || sharedSettings.ShowEarmarks {
		t.Fatalf("expected GetPerspectiveSettings ShowEarmarks=false for shared user, got %+v err=%v", sharedSettings, err)
	}
	sharedPersp, err := ctrl.GetPerspective(ctx, u2, persp.ID)
	if err != nil || sharedPersp.Settings.ShowEarmarks {
		t.Fatalf("expected GetPerspective ShowEarmarks=false for shared user, got %+v err=%v", sharedPersp, err)
	}
	sharedList, err := ctrl.ListPerspectives(ctx, u2)
	if err != nil || len(sharedList) != 1 || sharedList[0].Settings.ShowEarmarks {
		t.Fatalf("expected ListPerspectives ShowEarmarks=false for shared user, got %+v err=%v", sharedList, err)
	}
	// Shared editor updating settings must NOT overwrite owner's ShowEarmarks
	if _, err := ctrl.GrantPerspectiveAccess(ctx, u1, persp.ID, u2, models.AccessLevelEdit); err != nil {
		t.Fatalf("GrantPerspectiveAccess edit failed: %v", err)
	}
	showEarFalse := false
	showCatTrue := true
	updShared, err := ctrl.UpdatePerspectiveSettings(ctx, u2, persp.ID, models.PerspectiveSettingsInput{
		ShowEarmarks: &showEarFalse, ShowCategories: &showCatTrue,
	})
	if err != nil || updShared.ShowEarmarks || !updShared.ShowCategories {
		t.Fatalf("unexpected shared editor update result: %+v err=%v", updShared, err)
	}
	ownerSettingsAfter, err := ctrl.GetPerspectiveSettings(ctx, u1, persp.ID)
	if err != nil || !ownerSettingsAfter.ShowEarmarks || !ownerSettingsAfter.ShowCategories {
		t.Fatalf("expected owner ShowEarmarks to remain true after shared edit, got %+v err=%v", ownerSettingsAfter, err)
	}
}

func TestEarmarkCycleBounds_AllFrequenciesAndLeapYear(t *testing.T) {
	// 1. Weekly (interval=2 => 14-day cycle)
	weekly := &models.RecurringTransaction{
		Amount: -140, Frequency: models.RecurringFrequencyWeekly, Interval: 2, Earmark: true,
		Schedule: &models.RecurringSchedule{Type: models.RecurringScheduleTypeWeekday, Scope: "week", Weekday: "friday"},
	}
	refFri := time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC) // Monday -> next Friday 2026-06-12, 14 days prior = 2026-05-29
	s, d := controller.EarmarkCycleBounds(weekly, refFri)
	if s == nil || d == nil || s.Format("2006-01-02") != "2026-05-29" || d.Format("2006-01-02") != "2026-06-12" {
		t.Fatalf("unexpected weekly bounds: start=%v due=%v", s, d)
	}
	if amt := controller.ComputeEarmarkAmountOnDate(weekly, refFri, refFri); amt != 100 {
		t.Fatalf("expected 10/14 * 140 = 100, got %.2f", amt)
	}

	// 2. Bi-monthly first_fifteenth and fifteenth_last
	biFirst := &models.RecurringTransaction{
		Amount: -300, Frequency: models.RecurringFrequencyBiMonthly, Interval: 1, Earmark: true,
		Schedule: &models.RecurringSchedule{Type: models.RecurringScheduleTypeFirstFifteenth, Scope: "bi-monthly"},
	}
	refBi := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC) // cycle 2026-03-01 .. 2026-03-15
	s, d = controller.EarmarkCycleBounds(biFirst, refBi)
	if s == nil || d == nil || s.Format("2006-01-02") != "2026-03-01" || d.Format("2006-01-02") != "2026-03-15" {
		t.Fatalf("unexpected bi-monthly first_fifteenth bounds: start=%v due=%v", s, d)
	}
	biLast := &models.RecurringTransaction{
		Amount: -260, Frequency: models.RecurringFrequencyBiMonthly, Interval: 1, Earmark: true,
		Schedule: &models.RecurringSchedule{Type: models.RecurringScheduleTypeFifteenthLast, Scope: "bi-monthly"},
	}
	refFeb := time.Date(2026, 2, 20, 0, 0, 0, 0, time.UTC) // cycle 2026-02-15 .. 2026-02-28 (13 days)
	s, d = controller.EarmarkCycleBounds(biLast, refFeb)
	if s == nil || d == nil || s.Format("2006-01-02") != "2026-02-15" || d.Format("2006-01-02") != "2026-02-28" {
		t.Fatalf("unexpected bi-monthly fifteenth_last bounds: start=%v due=%v", s, d)
	}
	if amt := controller.ComputeEarmarkAmountOnDate(biLast, refFeb, refFeb); amt != 100 {
		t.Fatalf("expected 5/13 * 260 = 100, got %.2f", amt)
	}

	// 3. Monthly day_of_period
	monthly := &models.RecurringTransaction{
		Amount: -310, Frequency: models.RecurringFrequencyMonthly, Interval: 1, Earmark: true,
		Schedule: &models.RecurringSchedule{Type: models.RecurringScheduleTypeDayOfPeriod, Scope: "month", Day: intPtr(15)},
	}
	refMon := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC) // 2026-07-15 .. 2026-08-15 (31 days, 26 elapsed)
	s, d = controller.EarmarkCycleBounds(monthly, refMon)
	if s == nil || d == nil || s.Format("2006-01-02") != "2026-07-15" || d.Format("2006-01-02") != "2026-08-15" {
		t.Fatalf("unexpected monthly bounds: start=%v due=%v", s, d)
	}
	if amt := controller.ComputeEarmarkAmountOnDate(monthly, refMon, refMon); amt != 260 {
		t.Fatalf("expected 26/31 * 310 = 260, got %.2f", amt)
	}

	// 4. Yearly leap-year (2028 is a leap year => 366 days between 2028-01-01 and 2029-01-01)
	leapTax := &models.RecurringTransaction{
		Amount: -3660, Frequency: models.RecurringFrequencyYearly, Interval: 1, Earmark: true,
		LastDateApplied: strPtr("2028-01-01"),
		Schedule:        &models.RecurringSchedule{Type: models.RecurringScheduleTypeMonthDay, Scope: "year", Month: intPtr(1), Day: intPtr(1)},
	}
	refLeap := time.Date(2028, 7, 1, 0, 0, 0, 0, time.UTC) // 182 days elapsed of 366
	if amt := controller.ComputeEarmarkAmountOnDate(leapTax, refLeap, refLeap); amt != 1820 {
		t.Fatalf("expected 182/366 * 3660 = 1820 in leap year, got %.2f", amt)
	}
}

func TestUpdateRecurringTransaction_EarmarkValidationAndToggle(t *testing.T) {
	ctx := context.Background()
	ctrl, _, u1, _ := setupRecurringTestController(t)

	// Income cannot be updated to earmark=true
	inc, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(2000), Frequency: models.RecurringFrequencyMonthly, Entity: "Employer Payroll",
	})
	if err != nil {
		t.Fatalf("create income failed: %v", err)
	}
	if _, err := ctrl.UpdateRecurringTransaction(ctx, u1, inc.ID, models.RecurringTransactionRequest{
		Amount: floatPtr(2000), Frequency: models.RecurringFrequencyMonthly, Entity: "Employer Payroll", Earmark: boolPtr(true),
	}); err == nil {
		t.Fatalf("expected error updating positive income with earmark=true")
	}

	// Bill toggles earmark false -> true -> false cleanly
	bill, err := ctrl.CreateRecurringTransaction(ctx, u1, models.RecurringTransactionRequest{
		Amount: floatPtr(-600), Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: strPtr(time.Now().UTC().AddDate(0, 0, -45).Format("2006-01-02")),
		Entity:          "Utility Bill",
	})
	if err != nil || bill.Earmark || bill.EarmarkedAmount != 0 {
		t.Fatalf("expected default earmark=false and amount=0, got %+v err=%v", bill, err)
	}
	onBill, err := ctrl.UpdateRecurringTransaction(ctx, u1, bill.ID, models.RecurringTransactionRequest{
		Amount: floatPtr(-600), Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: bill.LastDateApplied, Entity: "Utility Bill", Earmark: boolPtr(true),
	})
	if err != nil || !onBill.Earmark || onBill.EarmarkedAmount != 600 || onBill.CycleStartDate == nil {
		t.Fatalf("expected earmark=true and 600 overdue earmark, got %+v err=%v", onBill, err)
	}
	offBill, err := ctrl.UpdateRecurringTransaction(ctx, u1, bill.ID, models.RecurringTransactionRequest{
		Amount: floatPtr(-600), Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: bill.LastDateApplied, Entity: "Utility Bill", Earmark: boolPtr(false),
	})
	if err != nil || offBill.Earmark || offBill.EarmarkedAmount != 0 || offBill.CycleStartDate != nil {
		t.Fatalf("expected earmark=false and 0 after toggle off, got %+v err=%v", offBill, err)
	}
}

func TestApplyEarmarksToPerspectiveView_TrendSeriesAndFutureDates(t *testing.T) {
	tax := &models.RecurringTransaction{
		Amount: -3650, Frequency: models.RecurringFrequencyYearly, Interval: 1, Earmark: true,
		LastDateApplied: strPtr("2026-01-01"),
		Schedule:        &models.RecurringSchedule{Type: models.RecurringScheduleTypeMonthDay, Scope: "year", Month: intPtr(1), Day: intPtr(1)},
	}
	baseTrend := []models.PerspectiveTrendPoint{
		{Date: "2025-12-01", TotalValue: 5000},
		{Date: "2026-01-01", TotalValue: 5000},
		{Date: "2026-11-30", TotalValue: 5000},
		{Date: "2026-12-05", TotalValue: 4800}, // pre-entered future transaction
	}
	refToday := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	adjTrend, adjTotal, todayEarmark := controller.ApplyEarmarksToPerspectiveView([]*models.RecurringTransaction{tax}, baseTrend, 4800, refToday)
	if todayEarmark != 3330 || adjTotal != 1470 {
		t.Fatalf("expected todayEarmark=3330 adjTotal=1470, got %.2f / %.2f", todayEarmark, adjTotal)
	}
	byDate := map[string]float64{}
	for _, pt := range adjTrend {
		byDate[pt.Date] = pt.TotalValue
	}
	if byDate["2025-12-01"] != 5000 || byDate["2026-01-01"] != 5000 {
		t.Fatalf("expected pre-cycle & cycle-start untouched at 5000, got pre=%.2f start=%.2f", byDate["2025-12-01"], byDate["2026-01-01"])
	}
	if byDate["2026-11-30"] != 1670 {
		t.Fatalf("expected today trend point=1670 (5000-3330), got %.2f", byDate["2026-11-30"])
	}
	// Pre-entered future point clamps at todayEarmark (no future accrual), matching adjTotal=1470
	if byDate["2026-12-05"] != 1470 {
		t.Fatalf("expected future trend point=1470 (4800-3330), got %.2f", byDate["2026-12-05"])
	}
}
