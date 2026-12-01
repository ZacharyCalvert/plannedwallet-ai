package controller

import (
	"net/http"
	"strings"
	"time"
)

const isoDateLayout = "2006-01-02"

func validateISODateFormat(dateStr, invalidCode, invalidMsg string) error {
	if _, err := time.Parse(isoDateLayout, dateStr); err != nil {
		return NewAppError(http.StatusBadRequest, invalidCode, invalidMsg)
	}
	return nil
}

func validateRequiredISODate(dateStr, missingCode, missingMsg, invalidCode, invalidMsg string) error {
	if strings.TrimSpace(dateStr) == "" {
		return NewAppError(http.StatusBadRequest, missingCode, missingMsg)
	}
	return validateISODateFormat(dateStr, invalidCode, invalidMsg)
}

func validateDefaultedISODate(dateStr string, now time.Time, invalidCode, invalidMsg string) (string, error) {
	trimmed := strings.TrimSpace(dateStr)
	if trimmed == "" {
		return now.UTC().Format(isoDateLayout), nil
	}
	if err := validateISODateFormat(trimmed, invalidCode, invalidMsg); err != nil {
		return "", err
	}
	return trimmed, nil
}

func validateOptionalISODate(raw *string, invalidCode, invalidMsg string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if err := validateISODateFormat(trimmed, invalidCode, invalidMsg); err != nil {
		return nil, err
	}
	return &trimmed, nil
}
