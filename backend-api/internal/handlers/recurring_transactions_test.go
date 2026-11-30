package handlers_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/plannedwallet/internal/models"
)

func TestRecurringTransactionsHandlers_LifecycleAndCascades(t *testing.T) {
	r, _ := setupTestRouter()
	token := registerAndGetToken(t, r, "hrt1", "hrt1@example.com", "SecurePass123!")
	otherTok := registerAndGetToken(t, r, "hrt2", "hrt2@example.com", "SecurePass123!")
	accID := createAccount(t, r, token, "Everyday Checking", "checking", "Recurring checking")

	wCat := doAuthedJSON(t, r, http.MethodPost, "/api/v1/categories", token, models.CategoryCreateRequest{Name: "Heating Utility"})
	if wCat.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating category, got %d", wCat.Code)
	}
	var cat models.CategoryResponse
	_ = json.Unmarshal(wCat.Body.Bytes(), &cat)

	// Invalid schedule on yearly frequency returns 400
	negAmt := -88.50
	wBad := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount:    &negAmt,
		Frequency: models.RecurringFrequencyYearly,
		Schedule:  &models.RecurringSchedule{Type: "nth_weekday", Scope: "month", Nth: intPtrH(1), Weekday: "sunday"},
		Entity:    "Invalid Bill",
	})
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for monthly scope on yearly frequency, got %d", wBad.Code)
	}

	// Short name >= 20 characters returns 400
	wLongName := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount:    &negAmt,
		Frequency: models.RecurringFrequencyMonthly,
		Name:      "TwentyCharactersName",
		Entity:    "Electric Utility",
	})
	if wLongName.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for 20-char name, got %d", wLongName.Code)
	}

	// Create negative recurring transaction (bill) and positive recurring transaction (income)
	applied := "2026-10-01"
	rem := true
	wBill := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		AccountID:       &accID,
		CategoryID:      &cat.ID,
		Amount:          &negAmt,
		LastDateApplied: &applied,
		Frequency:       models.RecurringFrequencyMonthly,
		Schedule:        &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtrH(1)},
		Name:            "Gas",
		Entity:          "Natural Gas Utility",
		Description:     "Monthly heating bill",
		Reminder:        &rem,
	})
	if wBill.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating bill, got %d: %s", wBill.Code, wBill.Body.String())
	}
	var createdBill models.RecurringTransactionResponse
	_ = json.Unmarshal(wBill.Body.Bytes(), &createdBill)
	if createdBill.Name != "Gas" {
		t.Fatalf("expected name='Gas', got %q", createdBill.Name)
	}

	posAmt := 2500.00
	wIncome := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		AccountID:       &accID,
		Amount:          &posAmt,
		LastDateApplied: &applied,
		Frequency:       models.RecurringFrequencyMonthly,
		Schedule:        &models.RecurringSchedule{Type: "day_of_period", Scope: "month", Day: intPtrH(15)},
		Name:            "Paycheck",
		Entity:          "Employer Payroll",
		Description:     "Monthly paycheck",
		Reminder:        &rem,
	})
	if wIncome.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating income, got %d: %s", wIncome.Code, wIncome.Body.String())
	}
	var createdIncome models.RecurringTransactionResponse
	_ = json.Unmarshal(wIncome.Body.Bytes(), &createdIncome)

	// Non-owner receives 404
	if wOther := doAuthedJSON(t, r, http.MethodGet, "/api/v1/recurring-transactions/"+createdBill.ID, otherTok, nil); wOther.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-owner accessing recurring transaction, got %d", wOther.Code)
	}

	// Reminders returns both overdue bill and overdue income
	wRem := doAuthedJSON(t, r, http.MethodGet, "/api/v1/recurring-transactions/reminders", token, nil)
	if wRem.Code != http.StatusOK {
		t.Fatalf("expected 200 on reminders, got %d", wRem.Code)
	}
	var remList []models.RecurringTransactionResponse
	_ = json.Unmarshal(wRem.Body.Bytes(), &remList)
	if len(remList) != 2 {
		t.Fatalf("expected 2 reminders (bill + income), got %d", len(remList))
	}

	// Apply both to account and verify checking record signs & last_date_applied
	applyDate := "2026-11-17"
	wApplyInc := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions/"+createdIncome.ID+"/apply", token, models.RecurringTransactionApplyRequest{
		Date: &applyDate,
	})
	if wApplyInc.Code != http.StatusCreated {
		t.Fatalf("expected 201 applying income, got %d: %s", wApplyInc.Code, wApplyInc.Body.String())
	}
	var appliedInc models.RecurringTransactionApplyResponse
	_ = json.Unmarshal(wApplyInc.Body.Bytes(), &appliedInc)
	if appliedInc.Record.Value != 2500.00 || appliedInc.RecurringTransaction.LastDateApplied == nil || *appliedInc.RecurringTransaction.LastDateApplied != applyDate {
		t.Fatalf("unexpected apply income response: %+v", appliedInc)
	}

	// Category delete and account delete cascade
	if w := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/categories/"+cat.ID, token, nil); w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting category, got %d", w.Code)
	}
	var afterCat models.RecurringTransactionResponse
	wGet := doAuthedJSON(t, r, http.MethodGet, "/api/v1/recurring-transactions/"+createdBill.ID, token, nil)
	_ = json.Unmarshal(wGet.Body.Bytes(), &afterCat)
	if afterCat.CategoryID != nil || afterCat.AccountID == nil {
		t.Fatalf("expected category_id=nil and account_id kept, got %+v", afterCat)
	}

	if w := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/accounts/"+accID, token, nil); w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting account, got %d", w.Code)
	}
	var afterAcc models.RecurringTransactionResponse
	wGet2 := doAuthedJSON(t, r, http.MethodGet, "/api/v1/recurring-transactions/"+createdBill.ID, token, nil)
	_ = json.Unmarshal(wGet2.Body.Bytes(), &afterAcc)
	if afterAcc.AccountID != nil || afterAcc.CategoryID != nil {
		t.Fatalf("expected account_id=nil and category_id=nil after account delete, got %+v", afterAcc)
	}

	// Update + Delete
	wUpd := doAuthedJSON(t, r, http.MethodPut, "/api/v1/recurring-transactions/"+createdIncome.ID, token, models.RecurringTransactionRequest{
		Amount:    &posAmt,
		Frequency: models.RecurringFrequencyMonthly,
		Name:      "Salary",
		Entity:    "Employer Payroll",
	})
	if wUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 updating recurring transaction, got %d", wUpd.Code)
	}
	if wDel := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/recurring-transactions/"+createdIncome.ID, token, nil); wDel.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting recurring transaction, got %d", wDel.Code)
	}

	// Bi-monthly payroll with 15th and last day flavor
	biPaid := "2026-11-15"
	wBi := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount:          &posAmt,
		LastDateApplied: &biPaid,
		Frequency:       models.RecurringFrequencyBiMonthly,
		Schedule:        &models.RecurringSchedule{Type: "fifteenth_last", Scope: "bi-monthly"},
		Name:            "BiMonthly",
		Entity:          "Employer Payroll",
	})
	if wBi.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating bi-monthly recurring transaction, got %d: %s", wBi.Code, wBi.Body.String())
	}
	var biRes models.RecurringTransactionResponse
	_ = json.Unmarshal(wBi.Body.Bytes(), &biRes)
	if biRes.Frequency != "bi-monthly" || biRes.NextDueDate == nil || *biRes.NextDueDate != "2026-11-30" {
		t.Fatalf("expected bi-monthly next_due_date=2026-11-30, got %+v", biRes)
	}

	// notify_days validation and persistence via HTTP endpoints
	remFalse := false
	wNoRem := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount: &negAmt, Frequency: models.RecurringFrequencyMonthly, Entity: "Trash Service",
		Reminder: &remFalse, NotifyDays: intPtrH(10),
	})
	if wNoRem.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when reminder=false and notify_days=10, got %d", wNoRem.Code)
	}
	wOverMax := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount: &negAmt, Frequency: models.RecurringFrequencyMonthly, Entity: "Trash Service",
		Reminder: &rem, NotifyDays: intPtrH(91),
	})
	if wOverMax.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when notify_days=91, got %d", wOverMax.Code)
	}
	wValidNotify := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount: &negAmt, Frequency: models.RecurringFrequencyMonthly, Entity: "Trash Service",
		Reminder: &rem, NotifyDays: intPtrH(21),
	})
	if wValidNotify.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid notify_days=21, got %d: %s", wValidNotify.Code, wValidNotify.Body.String())
	}
	var notifyRes models.RecurringTransactionResponse
	_ = json.Unmarshal(wValidNotify.Body.Bytes(), &notifyRes)
	if notifyRes.NotifyDays == nil || *notifyRes.NotifyDays != 21 {
		t.Fatalf("expected notify_days=21 in response, got %+v", notifyRes)
	}

	// earmark rejected on positive income (400), accepted on unlinked bill (201), and toggleable on perspective settings
	earmarkTrue := true
	wBadEarmark := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount: &posAmt, Frequency: models.RecurringFrequencyMonthly, Entity: "Payroll", Earmark: &earmarkTrue,
	})
	if wBadEarmark.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when earmark=true on positive income, got %d", wBadEarmark.Code)
	}
	wBillEarmark := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		Amount: &negAmt, Frequency: models.RecurringFrequencyYearly,
		LastDateApplied: &applied, Entity: "Annual Property Tax", Earmark: &earmarkTrue,
	})
	if wBillEarmark.Code != http.StatusCreated {
		t.Fatalf("expected 201 for earmarked unlinked bill, got %d: %s", wBillEarmark.Code, wBillEarmark.Body.String())
	}
	var earBillRes models.RecurringTransactionResponse
	_ = json.Unmarshal(wBillEarmark.Body.Bytes(), &earBillRes)
	if !earBillRes.Earmark {
		t.Fatalf("expected earmark=true on response, got %+v", earBillRes)
	}
	// PUT rejecting earmark=true on positive income
	wUpdBadEar := doAuthedJSON(t, r, http.MethodPut, "/api/v1/recurring-transactions/"+earBillRes.ID, token, models.RecurringTransactionRequest{
		Amount: &posAmt, Frequency: models.RecurringFrequencyYearly, Entity: "Payroll", Earmark: &earmarkTrue,
	})
	if wUpdBadEar.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when PUT sets earmark=true on positive income, got %d", wUpdBadEar.Code)
	}
}

func TestPerspectiveEarmarksHandlers_ToggleAndSharedPrivacy(t *testing.T) {
	r, _ := setupTestRouter()
	ownerTok := registerAndGetToken(t, r, "ear_owner", "ear_owner@example.com", "SecurePass123!")
	sharedTok := registerAndGetToken(t, r, "ear_shared", "ear_shared@example.com", "SecurePass123!")

	// Get shared user's ID via /users/:username
	wMe := doAuthedJSON(t, r, http.MethodGet, "/api/v1/users/ear_shared", sharedTok, nil)
	var sharedMe models.UserResponse
	_ = json.Unmarshal(wMe.Body.Bytes(), &sharedMe)

	// Create snapshot account with $10,000 balance
	snapID := createAccount(t, r, ownerTok, "Reserve Snapshot", "snapshot", "Reserve")
	snapVal := 10000.0
	wSnap := doAuthedJSON(t, r, http.MethodPost, "/api/v1/accounts/"+snapID+"/snapshots", ownerTok, models.AccountSnapshotCreateRequest{
		Value: &snapVal, SnapshotDate: "2026-01-01",
	})
	if wSnap.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating snapshot, got %d: %s", wSnap.Code, wSnap.Body.String())
	}

	// Create overdue unlinked earmarked bill (-$1,000 => 100% earmarked)
	billAmt := -1000.0
	earTrue := true
	oldApplied := "2025-01-01"
	wBill := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", ownerTok, models.RecurringTransactionRequest{
		Amount: &billAmt, Frequency: models.RecurringFrequencyMonthly,
		LastDateApplied: &oldApplied, Entity: "Annual Tax", Earmark: &earTrue,
	})
	if wBill.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating earmarked bill, got %d", wBill.Code)
	}
	var bill models.RecurringTransactionResponse
	_ = json.Unmarshal(wBill.Body.Bytes(), &bill)

	// Create perspective with show_earmarks=true
	wPersp := doAuthedJSON(t, r, http.MethodPost, "/api/v1/perspectives", ownerTok, models.PerspectiveCreateRequest{
		Name: "Earmark Overview", AccountIDs: []string{snapID}, RecurringTransactionIDs: []string{bill.ID},
		Settings: &models.PerspectiveSettingsInput{ShowEarmarks: &earTrue},
	})
	if wPersp.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating perspective, got %d: %s", wPersp.Code, wPersp.Body.String())
	}
	var persp models.PerspectiveResponse
	_ = json.Unmarshal(wPersp.Body.Bytes(), &persp)

	// Owner view reflects $9,000 (10,000 - 1,000)
	wViewOn := doAuthedJSON(t, r, http.MethodGet, "/api/v1/perspectives/"+persp.ID+"/view", ownerTok, nil)
	var viewOn models.PerspectiveViewResponse
	_ = json.Unmarshal(wViewOn.Body.Bytes(), &viewOn)
	if wViewOn.Code != http.StatusOK || !viewOn.Settings.ShowEarmarks || viewOn.CurrentTotalValue != 9000 {
		t.Fatalf("expected owner view ShowEarmarks=true total=9000, got code=%d view=%+v", wViewOn.Code, viewOn)
	}

	// Toggle show_earmarks OFF via PUT /settings -> owner view reflects $10,000
	earFalse := false
	wSetOff := doAuthedJSON(t, r, http.MethodPut, "/api/v1/perspectives/"+persp.ID+"/settings", ownerTok, models.PerspectiveSettingsInput{
		ShowEarmarks: &earFalse,
	})
	if wSetOff.Code != http.StatusOK {
		t.Fatalf("expected 200 toggling show_earmarks off, got %d", wSetOff.Code)
	}
	wViewOff := doAuthedJSON(t, r, http.MethodGet, "/api/v1/perspectives/"+persp.ID+"/view", ownerTok, nil)
	var viewOff models.PerspectiveViewResponse
	_ = json.Unmarshal(wViewOff.Body.Bytes(), &viewOff)
	if viewOff.Settings.ShowEarmarks || viewOff.CurrentTotalValue != 10000 {
		t.Fatalf("expected owner view ShowEarmarks=false total=10000, got %+v", viewOff)
	}

	// Toggle show_earmarks back ON and grant shared editor access
	_ = doAuthedJSON(t, r, http.MethodPut, "/api/v1/perspectives/"+persp.ID+"/settings", ownerTok, models.PerspectiveSettingsInput{ShowEarmarks: &earTrue})
	wGrant := doAuthedJSON(t, r, http.MethodPost, "/api/v1/perspectives/"+persp.ID+"/access", ownerTok, models.PerspectiveAccessGrantRequest{
		UserID: sharedMe.ID, AccessLevel: models.AccessLevelEdit,
	})
	if wGrant.Code != http.StatusOK && wGrant.Code != http.StatusCreated {
		t.Fatalf("expected 200/201 granting access, got %d: %s", wGrant.Code, wGrant.Body.String())
	}

	// Shared viewer gets unadjusted $10,000, show_earmarks=false, and stripped recurring earmark fields
	wSharedView := doAuthedJSON(t, r, http.MethodGet, "/api/v1/perspectives/"+persp.ID+"/view", sharedTok, nil)
	var sharedView models.PerspectiveViewResponse
	_ = json.Unmarshal(wSharedView.Body.Bytes(), &sharedView)
	if sharedView.CurrentTotalValue != 10000 || sharedView.Settings.ShowEarmarks || sharedView.RecurringTransactions[0].Earmark {
		t.Fatalf("expected shared view masked, got total=%.2f show=%v rec=%+v", sharedView.CurrentTotalValue, sharedView.Settings.ShowEarmarks, sharedView.RecurringTransactions)
	}
	wSharedSet := doAuthedJSON(t, r, http.MethodGet, "/api/v1/perspectives/"+persp.ID+"/settings", sharedTok, nil)
	var sharedSet models.PerspectiveSettings
	_ = json.Unmarshal(wSharedSet.Body.Bytes(), &sharedSet)
	if sharedSet.ShowEarmarks {
		t.Fatalf("expected shared GET /settings ShowEarmarks=false")
	}
	// Shared editor PUT /settings cannot overwrite owner's show_earmarks
	_ = doAuthedJSON(t, r, http.MethodPut, "/api/v1/perspectives/"+persp.ID+"/settings", sharedTok, models.PerspectiveSettingsInput{ShowEarmarks: &earFalse})
	wOwnerSet := doAuthedJSON(t, r, http.MethodGet, "/api/v1/perspectives/"+persp.ID+"/settings", ownerTok, nil)
	var ownerSet models.PerspectiveSettings
	_ = json.Unmarshal(wOwnerSet.Body.Bytes(), &ownerSet)
	if !ownerSet.ShowEarmarks {
		t.Fatalf("expected owner ShowEarmarks to remain true after shared editor PUT")
	}
}

func intPtrH(v int) *int { return &v }
