package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/plannedwallet/internal/models"
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// RegisterUser handles POST /api/v1/users
func (h *Handler) RegisterUser(c *gin.Context) {
	var req models.UserRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	if len(req.Username) < 3 || len(req.Username) > 50 || !usernameRegex.MatchString(req.Username) {
		h.sendError(c, http.StatusBadRequest, "INVALID_USERNAME", "Username must be 3-50 alphanumeric characters, hyphens, or underscores.")
		return
	}

	res, err := h.ctrl.RegisterUser(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ExchangePasswordForToken handles POST /api/v1/users/{username}/token
func (h *Handler) ExchangePasswordForToken(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", "Username path parameter is required.")
		return
	}

	var req models.TokenExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", "Password and totp_code are required.")
		return
	}

	res, err := h.ctrl.ExchangePasswordForToken(c.Request.Context(), username, req.Password, req.TOTPCode)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// RefreshToken handles POST /api/v1/users/{username}/token/refresh
func (h *Handler) RefreshToken(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", "Username path parameter is required.")
		return
	}

	res, err := h.ctrl.RefreshToken(c.Request.Context(), userID, username)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetUser handles GET /api/v1/users/{username}
func (h *Handler) GetUser(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", "Username path parameter is required.")
		return
	}

	res, err := h.ctrl.GetUser(c.Request.Context(), userID, username)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteUser handles DELETE /api/v1/users/{username}
func (h *Handler) DeleteUser(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", "Username path parameter is required.")
		return
	}

	if err := h.ctrl.DeleteUser(c.Request.Context(), userID, username); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
