package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/controller"
	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/trace"
)

// Handler serves as the view layer in the MVC architecture, translating
// HTTP requests/responses and interacting with the controller layer.
type Handler struct {
	ctrl     *controller.Controller
	auth     *auth.Service
	readOnly bool
}

func NewHandler(ctrl *controller.Controller, authService *auth.Service) *Handler {
	return &Handler{
		ctrl: ctrl,
		auth: authService,
	}
}

func (h *Handler) sendError(c *gin.Context, statusCode int, errCode, message string) {
	trace.LogError(c.Request.Context(), nil, "Handler error [%s]: %s (status %d)", errCode, message, statusCode)
	c.JSON(statusCode, models.ErrorResponse{
		Error:     errCode,
		Message:   message,
		Timestamp: time.Now().UTC(),
	})
}

func (h *Handler) handleError(c *gin.Context, err error) {
	var appErr *controller.AppError
	if errors.As(err, &appErr) {
		h.sendError(c, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	trace.LogError(c.Request.Context(), err, "Internal server error")
	h.sendError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error.")
}

func parseDate(dateStr string) error {
	_, err := time.Parse("2006-01-02", dateStr)
	return err
}

func (h *Handler) getUserID(c *gin.Context) (string, bool) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		h.sendError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Missing authenticated user.")
		return "", false
	}
	return userIDVal.(string), true
}

func bindStrictJSON(c *gin.Context, dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("unexpected trailing JSON data")
	}
	return binding.Validator.ValidateStruct(dst)
}

// Hello handles GET /api/v1/hello
func (h *Handler) Hello(c *gin.Context) {
	c.String(http.StatusOK, "world")
}

// Health handles GET /api/health and responds with {"status":"up"} once DB connection is confirmed.
func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.ctrl.HealthCheck(ctx); err != nil {
		trace.LogError(c.Request.Context(), err, "Database health check failed")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "down",
			"error":  "database unavailable",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "up",
	})
}
