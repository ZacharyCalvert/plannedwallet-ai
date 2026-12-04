package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/plannedwallet/internal/models"
)

// CreateLoanRecord handles POST /api/v1/accounts/:accountId/loan-records
func (h *Handler) CreateLoanRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	var req models.LoanRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request payload: "+err.Error())
		return
	}

	res, err := h.ctrl.CreateLoanRecord(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// ListLoanRecords handles GET /api/v1/accounts/:accountId/loan-records
func (h *Handler) ListLoanRecords(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	startDate, endDate := parseOptionalDateRange(c)

	res, err := h.ctrl.ListLoanRecords(c.Request.Context(), userID, accountID, startDate, endDate)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetLoanRecord handles GET /api/v1/accounts/:accountId/loan-records/:recordId
func (h *Handler) GetLoanRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	res, err := h.ctrl.GetLoanRecord(c.Request.Context(), userID, accountID, recordID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UpdateLoanRecord handles PUT /api/v1/accounts/:accountId/loan-records/:recordId
func (h *Handler) UpdateLoanRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	var req models.LoanRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request payload: "+err.Error())
		return
	}

	res, err := h.ctrl.UpdateLoanRecord(c.Request.Context(), userID, accountID, recordID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// DeleteLoanRecord handles DELETE /api/v1/accounts/:accountId/loan-records/:recordId
func (h *Handler) DeleteLoanRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	if err := h.ctrl.DeleteLoanRecord(c.Request.Context(), userID, accountID, recordID); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
