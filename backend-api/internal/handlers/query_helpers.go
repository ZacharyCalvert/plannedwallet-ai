package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// parseOptionalDateRange extracts optional start_date and end_date query parameters without format validation.
func parseOptionalDateRange(c *gin.Context) (*string, *string) {
	var startDate, endDate *string
	if s := c.Query("start_date"); s != "" {
		startDate = &s
	}
	if e := c.Query("end_date"); e != "" {
		endDate = &e
	}
	return startDate, endDate
}

// parseValidatedDateRange extracts and validates optional YYYY-MM-DD start_date and end_date query params.
func (h *Handler) parseValidatedDateRange(c *gin.Context) (*string, *string, bool) {
	startDate, endDate := parseOptionalDateRange(c)
	if startDate != nil {
		if err := parseDate(*startDate); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_QUERY_PARAM", "start_date must be formatted as YYYY-MM-DD.")
			return nil, nil, false
		}
	}
	if endDate != nil {
		if err := parseDate(*endDate); err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_QUERY_PARAM", "end_date must be formatted as YYYY-MM-DD.")
			return nil, nil, false
		}
	}
	return startDate, endDate, true
}

// parseRecordFilterQuery parses optional cleared, start_date, and end_date query parameters.
func (h *Handler) parseRecordFilterQuery(c *gin.Context) (*bool, *string, *string, bool) {
	var clearedFilter *bool
	if clearedStr := c.Query("cleared"); clearedStr != "" {
		val, err := strconv.ParseBool(clearedStr)
		if err != nil {
			h.sendError(c, http.StatusBadRequest, "INVALID_QUERY_PARAM", "cleared must be true or false.")
			return nil, nil, nil, false
		}
		clearedFilter = &val
	}
	startDate, endDate, ok := h.parseValidatedDateRange(c)
	if !ok {
		return nil, nil, nil, false
	}
	return clearedFilter, startDate, endDate, true
}
