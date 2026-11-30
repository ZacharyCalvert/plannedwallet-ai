package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/captcha"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/cors"
	"github.com/plannedwallet/internal/handlers"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

func setupSnapshotFlowRouter(subscriberAlwaysOn bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(trace.Middleware())
	r.Use(cors.Middleware())
	r.Use(gin.Recovery())

	repo := repository.NewMemoryRepository()
	captcha.SetCustomStore(captcha.NewRepoStore(repo))
	authService := auth.NewService("test-secret-key-12345", auth.DefaultExpirationSeconds)
	ctrl := controller.NewController(repo, authService)
	ctrl.SetSubscriberAlwaysOn(subscriberAlwaysOn)
	h := handlers.NewHandler(ctrl, authService)
	h.RegisterRoutes(r)
	return r
}

func TestAccountSnapshotFlowsAPI(t *testing.T) {
	r := setupSnapshotFlowRouter(true)

	token := registerAndGetToken(t, r, "snap_flows_api_u", "snap_flows_api@example.com", "Password123!")
	accountID := createAccount(t, r, token, "Brokerage Snapshot", "snapshot", "Long-term investment snapshot")

	// 1. Create money-in flow
	inAmt := 10000.0
	body, _ := json.Marshal(models.AccountSnapshotFlowCreateRequest{
		Amount: &inAmt, FlowDate: "2026-01-15", Description: "Initial funding",
	})
	req := newTestRequest(http.MethodPost, fmt.Sprintf("/api/v1/accounts/%s/flows", accountID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 on flow create, got %d: %s", w.Code, w.Body.String())
	}
	var created models.AccountSnapshotFlowResponse
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created flow: %v", err)
	}
	if created.Amount != 10000.0 || created.FlowDate != "2026-01-15" || created.Description != "Initial funding" {
		t.Fatalf("unexpected created flow: %+v", created)
	}

	// 2. List flows with date filter
	reqList := newTestRequest(http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows?start_date=2026-01-01&end_date=2026-12-31", accountID), nil)
	reqList.Header.Set("Authorization", "Bearer "+token)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, reqList)
	if wList.Code != http.StatusOK {
		t.Fatalf("expected 200 on list flows, got %d: %s", wList.Code, wList.Body.String())
	}
	var flows []models.AccountSnapshotFlowResponse
	if err := json.Unmarshal(wList.Body.Bytes(), &flows); err != nil || len(flows) != 1 {
		t.Fatalf("expected 1 flow, got %d (%v)", len(flows), err)
	}

	// 3. Get single flow
	reqGet := newTestRequest(http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows/%s", accountID, created.ID), nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	wGet := httptest.NewRecorder()
	r.ServeHTTP(wGet, reqGet)
	if wGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on get flow, got %d: %s", wGet.Code, wGet.Body.String())
	}

	// 4. Update flow to money-out
	outAmt := -2500.0
	newDesc := "Profit withdrawal"
	updBody, _ := json.Marshal(models.AccountSnapshotFlowUpdateRequest{
		Amount: &outAmt, Description: &newDesc,
	})
	reqUpd := newTestRequest(http.MethodPut, fmt.Sprintf("/api/v1/accounts/%s/flows/%s", accountID, created.ID), bytes.NewReader(updBody))
	reqUpd.Header.Set("Content-Type", "application/json")
	reqUpd.Header.Set("Authorization", "Bearer "+token)
	wUpd := httptest.NewRecorder()
	r.ServeHTTP(wUpd, reqUpd)
	if wUpd.Code != http.StatusOK {
		t.Fatalf("expected 200 on update flow, got %d: %s", wUpd.Code, wUpd.Body.String())
	}
	var updated models.AccountSnapshotFlowResponse
	_ = json.Unmarshal(wUpd.Body.Bytes(), &updated)
	if updated.Amount != -2500.0 || updated.Description != "Profit withdrawal" {
		t.Fatalf("unexpected updated flow: %+v", updated)
	}

	// 5. Delete flow
	reqDel := newTestRequest(http.MethodDelete, fmt.Sprintf("/api/v1/accounts/%s/flows/%s", accountID, created.ID), nil)
	reqDel.Header.Set("Authorization", "Bearer "+token)
	wDel := httptest.NewRecorder()
	r.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete flow, got %d: %s", wDel.Code, wDel.Body.String())
	}
}

func TestAccountSnapshotFlowsAPI_NonSubscriberForbidden(t *testing.T) {
	r := setupSnapshotFlowRouter(false)

	token := registerAndGetToken(t, r, "snap_flows_basic", "snap_flows_basic@example.com", "Password123!")
	accountID := createAccount(t, r, token, "Basic Snapshot", "snapshot", "Non-subscriber snapshot")

	reqList := newTestRequest(http.MethodGet, fmt.Sprintf("/api/v1/accounts/%s/flows", accountID), nil)
	reqList.Header.Set("Authorization", "Bearer "+token)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, reqList)
	if wList.Code != http.StatusForbidden {
		t.Fatalf("expected 403 PREMIUM_REQUIRED for non-subscriber, got %d: %s", wList.Code, wList.Body.String())
	}
}
