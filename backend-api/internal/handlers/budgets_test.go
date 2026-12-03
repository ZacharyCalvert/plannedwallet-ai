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
}
