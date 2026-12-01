package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/plannedwallet/internal/models"
)

// CreateCheckingRecord handles POST /api/v1/accounts/{accountId}/records
func (h *Handler) CreateCheckingRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	var req models.CheckingRecordCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if err := parseDate(req.DateSent); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_DATE_SENT", "date_sent must be formatted as YYYY-MM-DD.")
		return
	}

	if req.DateCleared != nil && *req.DateCleared != "" {
		if err := parseDate(*req.DateCleared); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_DATE_CLEARED", "date_cleared must be formatted as YYYY-MM-DD.")
			return
		}
	}

	res, err := h.ctrl.CreateCheckingRecord(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// CreateCheckingRecordsBulk handles POST /api/v1/accounts/{accountId}/records/bulk
func (h *Handler) CreateCheckingRecordsBulk(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	var req models.CheckingRecordBulkCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if code, msg, ok := validateBulkRecordDates(req.Records); !ok {
		h.sendError(c, http.StatusBadRequest, code, msg)
		return
	}

	res, err := h.ctrl.CreateCheckingRecordsBulk(c.Request.Context(), userID, accountID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func validateBulkRecordDates(records []models.CheckingRecordCreateRequest) (string, string, bool) {
	for _, item := range records {
		if err := parseDate(item.DateSent); err != nil {
			return "INVALID_DATE_SENT", "date_sent must be formatted as YYYY-MM-DD.", false
		}
		if item.DateCleared != nil && *item.DateCleared != "" {
			if err := parseDate(*item.DateCleared); err != nil {
				return "INVALID_DATE_CLEARED", "date_cleared must be formatted as YYYY-MM-DD.", false
			}
		}
	}
	return "", "", true
}

// ListCheckingRecords handles GET /api/v1/accounts/{accountId}/records
func (h *Handler) ListCheckingRecords(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")

	clearedFilter, startDateFilter, endDateFilter, ok := h.parseRecordFilterQuery(c)
	if !ok {
		return
	}

	res, err := h.ctrl.ListCheckingRecords(c.Request.Context(), userID, accountID, clearedFilter, startDateFilter, endDateFilter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetCheckingRecord handles GET /api/v1/accounts/{accountId}/records/{recordId}
func (h *Handler) GetCheckingRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	res, err := h.ctrl.GetCheckingRecord(c.Request.Context(), userID, accountID, recordID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateCheckingRecord handles PUT /api/v1/accounts/{accountId}/records/{recordId}
func (h *Handler) UpdateCheckingRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	var req models.CheckingRecordUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if err := parseDate(req.DateSent); err != nil {
		h.sendError(c, http.StatusBadRequest, "INVALID_DATE_SENT", "date_sent must be formatted as YYYY-MM-DD.")
		return
	}

	if req.DateCleared != nil && *req.DateCleared != "" {
		if err := parseDate(*req.DateCleared); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_DATE_CLEARED", "date_cleared must be formatted as YYYY-MM-DD.")
			return
		}
	}

	res, err := h.ctrl.UpdateCheckingRecord(c.Request.Context(), userID, accountID, recordID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// PatchCheckingRecord handles PATCH /api/v1/accounts/{accountId}/records/{recordId}
func (h *Handler) PatchCheckingRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	var req models.CheckingRecordPatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.sendError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if req.DateSent != nil {
		if err := parseDate(*req.DateSent); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_DATE_SENT", "date_sent must be formatted as YYYY-MM-DD.")
			return
		}
	}
	if req.DateCleared != nil && *req.DateCleared != "" {
		if err := parseDate(*req.DateCleared); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_DATE_CLEARED", "date_cleared must be formatted as YYYY-MM-DD.")
			return
		}
	}

	res, err := h.ctrl.PatchCheckingRecord(c.Request.Context(), userID, accountID, recordID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteCheckingRecord handles DELETE /api/v1/accounts/{accountId}/records/{recordId}
func (h *Handler) DeleteCheckingRecord(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	accountID := c.Param("accountId")
	recordID := c.Param("recordId")

	if err := h.ctrl.DeleteCheckingRecord(c.Request.Context(), userID, accountID, recordID); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
