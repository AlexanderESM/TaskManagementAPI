package validator

import (
	"strings"

	apperrors "taskmanagementapi/pkg/errors"
)

func Required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return apperrors.New(400, "VALIDATION_ERROR", field+" is required", map[string]string{"field": field})
	}
	return nil
}
