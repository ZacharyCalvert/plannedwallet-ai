package handlers

import (
	"net/http"
	"strconv"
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
	var req models.BudgetCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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
	res, err := h.ctrl.GetBudget(c.Request.Context(), userID, c.Param("budgetId"))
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
	var req models.BudgetUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	res, err := h.ctrl.UpdateBudget(c.Request.Context(), userID, c.Param("budgetId"), req)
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
	if err := h.ctrl.DeleteBudget(c.Request.Context(), userID, c.Param("budgetId")); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// GetBudgetView handles GET /api/v1/budgets/:budgetId/view
func (h *Handler) GetBudgetView(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	res, err := h.ctrl.GetBudgetView(c.Request.Context(), userID, c.Param("budgetId"), c.Query("as_of_date"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// LinkBudgetAccount handles POST /api/v1/budgets/:budgetId/accounts
func (h *Handler) LinkBudgetAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	var req models.BudgetAccountLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	if err := h.ctrl.LinkBudgetAccount(c.Request.Context(), userID, c.Param("budgetId"), req); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

// UnlinkBudgetAccount handles DELETE /api/v1/budgets/:budgetId/accounts/:accountId
func (h *Handler) UnlinkBudgetAccount(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	if err := h.ctrl.UnlinkBudgetAccount(c.Request.Context(), userID, c.Param("budgetId"), c.Param("accountId")); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// LinkBudgetRecurringTransaction handles POST /api/v1/budgets/:budgetId/recurring-transactions
func (h *Handler) LinkBudgetRecurringTransaction(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	var req models.BudgetRecurringLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	if err := h.ctrl.LinkBudgetRecurringTransaction(c.Request.Context(), userID, c.Param("budgetId"), req); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

// UnlinkBudgetRecurringTransaction handles DELETE /api/v1/budgets/:budgetId/recurring-transactions/:recurringId
func (h *Handler) UnlinkBudgetRecurringTransaction(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	var customDaily *float64
	if raw := strings.TrimSpace(c.Query("custom_daily_spend")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_QUERY_PARAM", "custom_daily_spend must be a valid number.")
			return
		}
		customDaily = &v
	}
	if err := h.ctrl.UnlinkBudgetRecurringTransaction(c.Request.Context(), userID, c.Param("budgetId"), c.Param("recurringId"), customDaily, c.Query("as_of_date")); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
