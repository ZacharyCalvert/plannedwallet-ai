package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/plannedwallet/internal/models"
)

// CreateBudgetLedgerEntry handles POST /api/v1/budgets/:budgetId/entries
func (h *Handler) CreateBudgetLedgerEntry(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	var req models.BudgetLedgerEntryRequest
	if err := bindStrictJSON(c, &req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	res, err := h.ctrl.CreateBudgetLedgerEntry(c.Request.Context(), userID, budgetID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// ListBudgetLedgerEntries handles GET /api/v1/budgets/:budgetId/entries
func (h *Handler) ListBudgetLedgerEntries(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	res, err := h.ctrl.ListBudgetLedgerEntries(c.Request.Context(), userID, budgetID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UpdateBudgetLedgerEntry handles PUT /api/v1/budgets/:budgetId/entries/:entryId
func (h *Handler) UpdateBudgetLedgerEntry(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	entryID := strings.TrimSpace(c.Param("entryId"))
	var req models.BudgetLedgerEntryRequest
	if err := bindStrictJSON(c, &req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	res, err := h.ctrl.UpdateBudgetLedgerEntry(c.Request.Context(), userID, budgetID, entryID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// DeleteBudgetLedgerEntry handles DELETE /api/v1/budgets/:budgetId/entries/:entryId
func (h *Handler) DeleteBudgetLedgerEntry(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	entryID := strings.TrimSpace(c.Param("entryId"))
	if err := h.ctrl.DeleteBudgetLedgerEntry(c.Request.Context(), userID, budgetID, entryID); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
