package handlers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
)

func TestUUIDPathValidationMiddleware(t *testing.T) {
	r := setupSnapshotFlowRouter(true)
	token := registerAndGetToken(t, r, "uuid_guard_u", "uuid_guard@example.com", "Password123!")
	validAccountID := createAccount(t, r, token, "Brokerage Snapshot", "snapshot", "Test snapshot")
	randomValidUUID := uuid.New().String()

	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/accounts/not-a-uuid"},
		{http.MethodGet, "/api/v1/accounts/not-a-uuid/flows"},
		{http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows/not-a-uuid", validAccountID)},
		{http.MethodPut, fmt.Sprintf("/api/v1/accounts/%s/flows/not-a-uuid", validAccountID)},
		{http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%s/flows/not-a-uuid", validAccountID)},
		{http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/snapshots/not-a-uuid", validAccountID)},
		{http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/records/not-a-uuid", validAccountID)},
		{http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/reconcile-reports/not-a-uuid", validAccountID)},
		{http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/stores/not-a-uuid", validAccountID)},
		{http.MethodGet, "/api/v1/assets/not-a-uuid"},
		{http.MethodGet, "/api/v1/categories/not-a-uuid"},
		{http.MethodGet, "/api/v1/perspectives/not-a-uuid"},
		{http.MethodGet, "/api/v1/recurring-transactions/not-a-uuid"},
		{http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%s/access/not-a-uuid", validAccountID)},
	}

	for _, tc := range cases {
		req := newTestRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s %s: expected 400 Bad Request, got %d: %s", tc.method, tc.path, w.Code, w.Body.String())
			continue
		}
		var errRes models.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &errRes); err != nil || errRes.Error != "INVALID_ID" {
			t.Errorf("%s %s: expected error code INVALID_ID, got %s", tc.method, tc.path, w.Body.String())
		}
	}

	// Valid nonexistent UUID passes middleware and reaches controller (404, not 400)
	reqValid := newTestRequest(http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows", randomValidUUID), nil)
	reqValid.Header.Set("Authorization", "Bearer "+token)
	wValid := httptest.NewRecorder()
	r.ServeHTTP(wValid, reqValid)
	if wValid.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for valid nonexistent account UUID, got %d: %s", wValid.Code, wValid.Body.String())
	}

	// Valid account + valid nonexistent flow UUID returns 404 (not 400)
	reqFlow := newTestRequest(http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows/%s", validAccountID, randomValidUUID), nil)
	reqFlow.Header.Set("Authorization", "Bearer "+token)
	wFlow := httptest.NewRecorder()
	r.ServeHTTP(wFlow, reqFlow)
	if wFlow.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for valid nonexistent flow UUID, got %d: %s", wFlow.Code, wFlow.Body.String())
	}
}
