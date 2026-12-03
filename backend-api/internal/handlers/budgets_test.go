package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/plannedwallet/internal/auth"
)

func TestHTTP_BudgetCRUD(t *testing.T) {
	r, _ := setupTestRouter()
	authSvc := auth.NewService("test-secret-key-12345", auth.DefaultExpirationSeconds)
	token := registerAndIssueToken(t, authSvc, uuid.New().String(), "http_budget_user")

	// Create budget without optional description
	createBody := `{"name":"Monthly Spend","daily_spend_limit":60,"account_ids":[],"excluded_category_ids":[]}`
	req := newTestRequest(http.MethodPost, "/api/v1/budgets", bytes.NewBufferString(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		ID              string  `json:"id"`
		Name            string  `json:"name"`
		DailySpendLimit float64 `json:"daily_spend_limit"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	// List budgets
	listReq := newTestRequest(http.MethodGet, "/api/v1/budgets", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, listReq)
	if wList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from list, got %d: %s", wList.Code, wList.Body.String())
	}

	// Update budget
	updateBody := `{"name":"Updated Spend","description":"Updated desc","daily_spend_limit":85,"account_ids":[],"excluded_category_ids":[]}`
	updReq := newTestRequest(http.MethodPut, "/api/v1/budgets/"+created.ID, bytes.NewBufferString(updateBody))
	updReq.Header.Set("Authorization", "Bearer "+token)
	updReq.Header.Set("Content-Type", "application/json")
	wUpd := httptest.NewRecorder()
	r.ServeHTTP(wUpd, updReq)
	if wUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from update, got %d: %s", wUpd.Code, wUpd.Body.String())
	}

	// Invalid UUID returns 400 INVALID_ID
	badIDReq := newTestRequest(http.MethodGet, "/api/v1/budgets/not-a-uuid", nil)
	badIDReq.Header.Set("Authorization", "Bearer "+token)
	wBadID := httptest.NewRecorder()
	r.ServeHTTP(wBadID, badIDReq)
	if wBadID.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid UUID, got %d", wBadID.Code)
	}

	// Delete budget
	delReq := newTestRequest(http.MethodDelete, "/api/v1/budgets/"+created.ID, nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	wDel := httptest.NewRecorder()
	r.ServeHTTP(wDel, delReq)
	if wDel.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d", wDel.Code)
	}

	// Create ledger budget + ledger entry CRUD
	ledBody := `{"name":"Ledger","budget_type":"ledger","daily_spend_limit":55,"start_date":"2026-04-01","account_ids":[],"excluded_category_ids":[]}`
	ledReq := newTestRequest(http.MethodPost, "/api/v1/budgets", bytes.NewBufferString(ledBody))
	ledReq.Header.Set("Authorization", "Bearer "+token)
	ledReq.Header.Set("Content-Type", "application/json")
	wLed := httptest.NewRecorder()
	r.ServeHTTP(wLed, ledReq)
	if wLed.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for ledger budget, got %d: %s", wLed.Code, wLed.Body.String())
	}
	var ledCreated struct {
		ID        string  `json:"id"`
		StartDate *string `json:"start_date"`
	}
	if err := json.Unmarshal(wLed.Body.Bytes(), &ledCreated); err != nil || ledCreated.StartDate == nil || *ledCreated.StartDate != "2026-04-01" {
		t.Fatalf("unexpected ledger budget response: %+v err=%v", ledCreated, err)
	}

	entryBody := `{"amount":-19.75,"entry_date":"2026-04-15","entity":"Coffee Shop","description":"Latte"}`
	entryReq := newTestRequest(http.MethodPost, "/api/v1/budgets/"+ledCreated.ID+"/entries", bytes.NewBufferString(entryBody))
	entryReq.Header.Set("Authorization", "Bearer "+token)
	entryReq.Header.Set("Content-Type", "application/json")
	wEntry := httptest.NewRecorder()
	r.ServeHTTP(wEntry, entryReq)
	if wEntry.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for ledger entry, got %d: %s", wEntry.Code, wEntry.Body.String())
	}
	var entryCreated struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(wEntry.Body.Bytes(), &entryCreated); err != nil {
		t.Fatalf("unmarshal entry failed: %v", err)
	}

	listEntriesReq := newTestRequest(http.MethodGet, "/api/v1/budgets/"+ledCreated.ID+"/entries", nil)
	listEntriesReq.Header.Set("Authorization", "Bearer "+token)
	wListEntries := httptest.NewRecorder()
	r.ServeHTTP(wListEntries, listEntriesReq)
	if wListEntries.Code != http.StatusOK {
		t.Fatalf("expected 200 OK listing ledger entries, got %d", wListEntries.Code)
	}

	delEntryReq := newTestRequest(http.MethodDelete, "/api/v1/budgets/"+ledCreated.ID+"/entries/"+entryCreated.ID, nil)
	delEntryReq.Header.Set("Authorization", "Bearer "+token)
	wDelEntry := httptest.NewRecorder()
	r.ServeHTTP(wDelEntry, delEntryReq)
	if wDelEntry.Code != http.StatusNoContent {
		t.Fatalf("expected 204 deleting ledger entry, got %d", wDelEntry.Code)
	}
}
