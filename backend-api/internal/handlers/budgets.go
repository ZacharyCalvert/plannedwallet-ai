package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/plannedwallet/internal/models"
)

// CreateBudget handles POST /api/v1/budgets
func (h *Handler) CreateBudget(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	var req models.BudgetRequest
	if err := bindStrictJSON(c, &req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	res, err := h.ctrl.CreateBudget(c.Request.Context(), userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// ListBudgets handles GET /api/v1/budgets
func (h *Handler) ListBudgets(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	res, err := h.ctrl.ListBudgets(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetBudget handles GET /api/v1/budgets/:budgetId
func (h *Handler) GetBudget(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	res, err := h.ctrl.GetBudget(c.Request.Context(), userID, budgetID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UpdateBudget handles PUT /api/v1/budgets/:budgetId
func (h *Handler) UpdateBudget(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	var req models.BudgetRequest
	if err := bindStrictJSON(c, &req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	res, err := h.ctrl.UpdateBudget(c.Request.Context(), userID, budgetID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// DeleteBudget handles DELETE /api/v1/budgets/:budgetId
func (h *Handler) DeleteBudget(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	budgetID := strings.TrimSpace(c.Param("budgetId"))
	if err := h.ctrl.DeleteBudget(c.Request.Context(), userID, budgetID); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
