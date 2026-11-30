package controller

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func validateUUID(raw, fieldName string) error {
	if _, err := uuid.Parse(strings.TrimSpace(raw)); err != nil {
		return NewAppError(http.StatusBadRequest, "INVALID_ID", fmt.Sprintf("Invalid UUID format for %s.", fieldName))
	}
	return nil
}

func validateUUIDSlice(ids []string, fieldName string) error {
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			continue
		}
		if err := validateUUID(id, fieldName); err != nil {
			return err
		}
	}
	return nil
}
