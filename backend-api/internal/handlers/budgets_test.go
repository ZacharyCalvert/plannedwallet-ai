package handlers_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/plannedwallet/internal/models"
)

func TestBudgetsHandlers_FullLifecycleAndIsolation(t *testing.T) {
	r, _ := setupTestRouter()
	token := registerAndGetToken(t, r, "hbud1", "hbud1@example.com", "SecurePass123!")
	otherTok := registerAndGetToken(t, r, "hbud2", "hbud2@example.com", "SecurePass123!")

	chkID := createAccount(t, r, token, "Everyday Checking", "checking", "Budget checking")
	ccID := createAccount(t, r, token, "Everyday Credit Card", "credit card", "Budget card")
	snapID := createAccount(t, r, token, "Retirement Snapshot", "snapshot", "Non-budget snapshot")

	incAmt := 36500.0
	wInc := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		AccountID: &chkID, Amount: &incAmt, Frequency: models.RecurringFrequencyYearly, Name: "Paycheck", Entity: "Employer Payroll",
	})
	if wInc.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating income, got %d: %s", wInc.Code, wInc.Body.String())
	}
	var inc models.RecurringTransactionResponse
	_ = json.Unmarshal(wInc.Body.Bytes(), &inc)

	billAmt := -7300.0
	wBill := doAuthedJSON(t, r, http.MethodPost, "/api/v1/recurring-transactions", token, models.RecurringTransactionRequest{
		AccountID: &chkID, Amount: &billAmt, Frequency: models.RecurringFrequencyYearly, Name: "Rent", Entity: "Property Management",
	})
	if wBill.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating bill, got %d: %s", wBill.Code, wBill.Body.String())
	}
	var bill models.RecurringTransactionResponse
	_ = json.Unmarshal(wBill.Body.Bytes(), &bill)

	// Reject snapshot account
	custom50 := 50.0
	if w := doAuthedJSON(t, r, http.MethodPost, "/api/v1/budgets", token, models.BudgetCreateRequest{
		Name: "Bad Snapshot", CustomDailySpend: &custom50, AccountIDs: []string{snapID},
	}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for snapshot account, got %d", w.Code)
	}

	// Reject auto mode when bills >= income
	if w := doAuthedJSON(t, r, http.MethodPost, "/api/v1/budgets", token, models.BudgetCreateRequest{
		Name: "Deficit", AccountIDs: []string{chkID}, RecurringTransactionIDs: []string{bill.ID},
	}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bills >= income in auto mode, got %d", w.Code)
	}

	// Create auto budget
	wCreate := doAuthedJSON(t, r, http.MethodPost, "/api/v1/budgets", token, models.BudgetCreateRequest{
		Name: "Household Spending", Description: "Daily budget", AccountIDs: []string{chkID}, RecurringTransactionIDs: []string{inc.ID, bill.ID},
	})
	if wCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating budget, got %d: %s", wCreate.Code, wCreate.Body.String())
	}
	var created models.BudgetResponse
	_ = json.Unmarshal(wCreate.Body.Bytes(), &created)
	if created.DailySpendLimit != 80.0 {
		t.Fatalf("expected auto daily spend limit 80.0, got %.2f", created.DailySpendLimit)
	}

	// Non-owner receives 404; malformed UUID returns 400
	if w := doAuthedJSON(t, r, http.MethodGet, "/api/v1/budgets/"+created.ID, otherTok, nil); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-owner, got %d", w.Code)
	}
	if w := doAuthedJSON(t, r, http.MethodGet, "/api/v1/budgets/not-a-uuid", token, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed budgetId, got %d", w.Code)
	}

	// Link & unlink credit card account
	if w := doAuthedJSON(t, r, http.MethodPost, "/api/v1/budgets/"+created.ID+"/accounts", token, models.BudgetAccountLinkRequest{AccountID: ccID}); w.Code != http.StatusCreated {
		t.Fatalf("expected 201 linking account, got %d: %s", w.Code, w.Body.String())
	}
	if w := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/budgets/"+created.ID+"/accounts/"+ccID, token, nil); w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 unlinking account, got %d", w.Code)
	}

	// Checking record with recurring_transaction_id & exclude_from_budget persists via HTTP
	recVal := -120.0
	excl := true
	wRec := doAuthedJSON(t, r, http.MethodPost, "/api/v1/accounts/"+chkID+"/records", token, models.CheckingRecordCreateRequest{
		Value: &recVal, DateSent: created.StartDate, Entity: "Transfer", RecurringTransactionID: &bill.ID, ExcludeFromBudget: &excl,
	})
	if wRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating record, got %d: %s", wRec.Code, wRec.Body.String())
	}
	var rec models.CheckingRecordResponse
	_ = json.Unmarshal(wRec.Body.Bytes(), &rec)
	if rec.RecurringTransactionID == nil || *rec.RecurringTransactionID != bill.ID || !rec.ExcludeFromBudget {
		t.Fatalf("unexpected record budget fields: %+v", rec)
	}

	// Update budget to custom limit & fetch view
	custom60 := 60.0
	wUpd := doAuthedJSON(t, r, http.MethodPut, "/api/v1/budgets/"+created.ID, token, models.BudgetUpdateRequest{
		Name: "Household Spending", Description: "Stricter cap", CustomDailySpend: &custom60,
	})
	if wUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 updating budget, got %d: %s", wUpd.Code, wUpd.Body.String())
	}
	wView := doAuthedJSON(t, r, http.MethodGet, "/api/v1/budgets/"+created.ID+"/view", token, nil)
	if wView.Code != http.StatusOK {
		t.Fatalf("expected 200 getting budget view, got %d: %s", wView.Code, wView.Body.String())
	}
	var view models.BudgetViewResponse
	_ = json.Unmarshal(wView.Body.Bytes(), &view)
	if view.Budget.DailySpendLimit != 60.0 || len(view.DailyPoints) < 1 {
		t.Fatalf("unexpected budget view: %+v", view)
	}

	// Unlink recurring tx with custom_daily_spend query param & hard-delete budget
	if w := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/budgets/"+created.ID+"/recurring-transactions/"+inc.ID+"?custom_daily_spend=55", token, nil); w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 unlinking recurring tx, got %d: %s", w.Code, w.Body.String())
	}
	if w := doAuthedJSON(t, r, http.MethodDelete, "/api/v1/budgets/"+created.ID, token, nil); w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting budget, got %d", w.Code)
	}
	if w := doAuthedJSON(t, r, http.MethodGet, "/api/v1/budgets/"+created.ID, token, nil); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", w.Code)
	}
}
