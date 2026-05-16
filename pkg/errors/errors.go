package errors

import "net/http"

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details"`
	Status  int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(status int, code, message string, details any) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
		Status:  status,
	}
}

var (
	ErrUnauthorized = New(http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized", nil)
	ErrForbidden    = New(http.StatusForbidden, "FORBIDDEN", "Forbidden", nil)
	ErrNotFound     = New(http.StatusNotFound, "NOT_FOUND", "Resource not found", nil)
	ErrConflict     = New(http.StatusConflict, "CONFLICT", "Conflict", nil)
	ErrBadRequest   = New(http.StatusBadRequest, "BAD_REQUEST", "Bad request", nil)
	ErrUserNotFound = New(http.StatusNotFound, "USER_NOT_FOUND", "User not found", nil)
)
