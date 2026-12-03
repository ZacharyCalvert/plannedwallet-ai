package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plannedwallet/internal/auth"
)

func registerAndIssueToken(t *testing.T, authSvc *auth.Service, userID, username string) string {
	t.Helper()
	token, err := authSvc.GenerateToken(userID, username, false, true, 1)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	return token
}

func TestHTTP_CreditCardAlertLifecycle(t *testing.T) {
	r, h := setupTestRouter()
	_ = h
	authSvc := auth.NewService("test-secret-key-12345", auth.DefaultExpirationSeconds)
	token := registerAndIssueToken(t, authSvc, "u-http-1", "http_alert_user")

	// Create credit card account with alert_on
	createBody := `{"name":"Everyday Card","type":"credit card","description":"Card","alert_on":"2026-04-30","alert_day":30}`
	req := newTestRequest(http.MethodPost, "/api/v1/accounts", bytes.NewBufferString(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		ID       string  `json:"id"`
		AlertOn  *string `json:"alert_on"`
		AlertDay *int    `json:"alert_day"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if created.AlertOn == nil || *created.AlertOn != "2026-04-30" || created.AlertDay == nil || *created.AlertDay != 30 {
		t.Fatalf("unexpected alert fields: %+v", created)
	}

	// Mark paid with empty body
	paidReq := newTestRequest(http.MethodPost, "/api/v1/accounts/"+created.ID+"/alert/paid", nil)
	paidReq.Header.Set("Authorization", "Bearer "+token)
	wPaid := httptest.NewRecorder()
	r.ServeHTTP(wPaid, paidReq)
	if wPaid.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from paid endpoint, got %d: %s", wPaid.Code, wPaid.Body.String())
	}
	if err := json.Unmarshal(wPaid.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal paid failed: %v", err)
	}
	if created.AlertOn == nil || *created.AlertOn != "2026-05-30" {
		t.Fatalf("expected 2026-05-30 after paid, got %v", created.AlertOn)
	}

	// PATCH with explicit null clears alert
	patchReq := newTestRequest(http.MethodPatch, "/api/v1/accounts/"+created.ID, bytes.NewBufferString(`{"alert_on":null}`))
	patchReq.Header.Set("Authorization", "Bearer "+token)
	patchReq.Header.Set("Content-Type", "application/json")
	wPatch := httptest.NewRecorder()
	r.ServeHTTP(wPatch, patchReq)
	if wPatch.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from PATCH clear, got %d: %s", wPatch.Code, wPatch.Body.String())
	}
	if err := json.Unmarshal(wPatch.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal patch failed: %v", err)
	}
	if created.AlertOn != nil || created.AlertDay != nil {
		t.Fatalf("expected null alert fields after PATCH clear, got %+v", created)
	}
}
