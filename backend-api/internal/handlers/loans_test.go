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

func TestHTTP_LoanAccountAndRecordsLifecycle(t *testing.T) {
	r, _ := setupTestRouter()
	authSvc := auth.NewService("test-secret-key-12345", auth.DefaultExpirationSeconds)
	token := registerAndIssueToken(t, authSvc, uuid.New().String(), "http_loan_user")

	// Create loan account with mid-term tracking baseline and alert day
	createBody := `{
		"name": "Home Mortgage",
		"type": "loan",
		"description": "Primary residence mortgage",
		"alert_day": 1,
		"as_of_date": "2026-12-04",
		"loan_details": {
			"start_date": "2022-05-01",
			"original_principal": 350000,
			"tracking_start_principal": 310000
		}
	}`
	req := newTestRequest(http.MethodPost, "/api/v1/accounts", bytes.NewBufferString(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for loan account, got %d: %s", w.Code, w.Body.String())
	}

	var accResp struct {
		ID          string  `json:"id"`
		AlertOn     *string `json:"alert_on"`
		LoanDetails *struct {
			StartDate              string   `json:"start_date"`
			OriginalPrincipal      float64  `json:"original_principal"`
			TrackingStartDate      *string  `json:"tracking_start_date"`
			TrackingStartPrincipal *float64 `json:"tracking_start_principal"`
			LastPaidDate           *string  `json:"last_paid_date"`
		} `json:"loan_details"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &accResp); err != nil {
		t.Fatalf("unmarshal loan account failed: %v", err)
	}
	if accResp.LoanDetails == nil || accResp.LoanDetails.TrackingStartDate == nil || *accResp.LoanDetails.TrackingStartDate != "2026-12-04" {
		t.Fatalf("unexpected loan_details: %+v", accResp.LoanDetails)
	}

	// Log loan payment with advance_alert: true
	recBody := `{"payment_date":"2027-01-01","payment_amount":2100,"principal_remaining":309200,"description":"Jan mortgage","advance_alert":true}`
	recReq := newTestRequest(http.MethodPost, "/api/v1/accounts/"+accResp.ID+"/loan-records", bytes.NewBufferString(recBody))
	recReq.Header.Set("Authorization", "Bearer "+token)
	recReq.Header.Set("Content-Type", "application/json")
	wRec := httptest.NewRecorder()
	r.ServeHTTP(wRec, recReq)
	if wRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for loan record, got %d: %s", wRec.Code, wRec.Body.String())
	}
	var recCreateResp struct {
		Record struct {
			ID                 string  `json:"id"`
			PrincipalRemaining float64 `json:"principal_remaining"`
		} `json:"record"`
		Account struct {
			AlertOn     *string `json:"alert_on"`
			LoanDetails struct {
				LastPaidDate *string `json:"last_paid_date"`
			} `json:"loan_details"`
		} `json:"account"`
	}
	if err := json.Unmarshal(wRec.Body.Bytes(), &recCreateResp); err != nil {
		t.Fatalf("unmarshal loan record create resp failed: %v", err)
	}
	if recCreateResp.Account.AlertOn == nil || *recCreateResp.Account.AlertOn != "2027-02-01" {
		t.Fatalf("expected alert_on advanced to 2027-02-01, got %v", recCreateResp.Account.AlertOn)
	}
	if recCreateResp.Account.LoanDetails.LastPaidDate == nil || *recCreateResp.Account.LoanDetails.LastPaidDate != "2027-01-01" {
		t.Fatalf("expected last_paid_date=2027-01-01, got %v", recCreateResp.Account.LoanDetails.LastPaidDate)
	}

	// List & get loan record
	listReq := newTestRequest(http.MethodGet, "/api/v1/accounts/"+accResp.ID+"/loan-records?start_date=2027-01-01", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, listReq)
	if wList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK listing loan records, got %d: %s", wList.Code, wList.Body.String())
	}

	// Update loan record
	updBody := `{"payment_date":"2027-01-01","payment_amount":2200,"principal_remaining":309100,"description":"Jan mortgage + extra"}`
	updReq := newTestRequest(http.MethodPut, "/api/v1/accounts/"+accResp.ID+"/loan-records/"+recCreateResp.Record.ID, bytes.NewBufferString(updBody))
	updReq.Header.Set("Authorization", "Bearer "+token)
	updReq.Header.Set("Content-Type", "application/json")
	wUpd := httptest.NewRecorder()
	r.ServeHTTP(wUpd, updReq)
	if wUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 OK updating loan record, got %d: %s", wUpd.Code, wUpd.Body.String())
	}

	// Invalid UUID returns 400
	badReq := newTestRequest(http.MethodGet, "/api/v1/accounts/"+accResp.ID+"/loan-records/not-a-uuid", nil)
	badReq.Header.Set("Authorization", "Bearer "+token)
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, badReq)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid record UUID, got %d", wBad.Code)
	}

	// Delete loan record
	delReq := newTestRequest(http.MethodDelete, "/api/v1/accounts/"+accResp.ID+"/loan-records/"+recCreateResp.Record.ID, nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	wDel := httptest.NewRecorder()
	r.ServeHTTP(wDel, delReq)
	if wDel.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content deleting loan record, got %d", wDel.Code)
	}
}
