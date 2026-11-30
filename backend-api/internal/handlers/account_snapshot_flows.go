package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/plannedwallet/internal/models"
)

// CreateAccountSnapshotFlow handles POST /api/v1/accounts/:accountId/flows
func (h *Handler) CreateAccountSnapshotFlow(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	var req models.AccountSnapshotFlowCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request payload: "+err.Error())
		return
	}

	res, err := h.ctrl.CreateAccountSnapshotFlow(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// ListAccountSnapshotFlows handles GET /api/v1/accounts/:accountId/flows
func (h *Handler) ListAccountSnapshotFlows(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	var startDate, endDate *string
	if s := c.Query("start_date"); s != "" {
		startDate = &s
	}
	if e := c.Query("end_date"); e != "" {
		endDate = &e
	}

	res, err := h.ctrl.ListAccountSnapshotFlows(c.Request.Context(), userID, accountID, startDate, endDate)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetAccountSnapshotFlow handles GET /api/v1/accounts/:accountId/flows/:flowId
func (h *Handler) GetAccountSnapshotFlow(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	flowID := c.Param("flowId")

	res, err := h.ctrl.GetAccountSnapshotFlow(c.Request.Context(), userID, accountID, flowID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UpdateAccountSnapshotFlow handles PUT /api/v1/accounts/:accountId/flows/:flowId
func (h *Handler) UpdateAccountSnapshotFlow(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	flowID := c.Param("flowId")

	var req models.AccountSnapshotFlowUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request payload: "+err.Error())
		return
	}

	res, err := h.ctrl.UpdateAccountSnapshotFlow(c.Request.Context(), userID, accountID, flowID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// DeleteAccountSnapshotFlow handles DELETE /api/v1/accounts/:accountId/flows/:flowId
func (h *Handler) DeleteAccountSnapshotFlow(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	flowID := c.Param("flowId")

	if err := h.ctrl.DeleteAccountSnapshotFlow(c.Request.Context(), userID, accountID, flowID); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
