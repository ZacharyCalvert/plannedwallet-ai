package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/plannedwallet/internal/models"
)

// CreateAccount handles POST /api/v1/accounts
func (h *Handler) CreateAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	var req models.AccountCreationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	res, err := h.ctrl.CreateAccount(c.Request.Context(), userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListAccounts handles GET /api/v1/accounts
func (h *Handler) ListAccounts(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	res, err := h.ctrl.ListAccounts(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetAccount handles GET /api/v1/accounts/:accountId
func (h *Handler) GetAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	accountID := c.Param("accountId")
	res, err := h.ctrl.GetAccount(c.Request.Context(), userID, accountID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// PatchAccount handles PATCH /api/v1/accounts/:accountId (updates account name and/or description)
func (h *Handler) PatchAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	accountID := strings.TrimSpace(c.Param("accountId"))
	var req models.AccountPatchRequest
	if err := bindStrictJSON(c, &req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	res, err := h.ctrl.PatchAccount(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// MarkAccountAlertPaid handles POST /api/v1/accounts/:accountId/alert/paid
func (h *Handler) MarkAccountAlertPaid(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	accountID := strings.TrimSpace(c.Param("accountId"))
	var req models.AccountAlertPaidRequest
	if c.Request.ContentLength != 0 {
		if err := bindStrictJSON(c, &req); err != nil {
			h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
	}

	res, err := h.ctrl.MarkAccountAlertPaid(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteAccount handles DELETE /api/v1/accounts/:accountId
func (h *Handler) DeleteAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	accountID := strings.TrimSpace(c.Param("accountId"))
	if err := h.ctrl.DeleteAccount(c.Request.Context(), userID, accountID); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
