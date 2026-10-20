package httpkit

import "net/http"

type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

func New(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func Validation(fields map[string]string) *AppError {
	return &AppError{Status: http.StatusUnprocessableEntity, Code: "VALIDATION_FAILED",
		Message: "validation failed", Fields: fields}
}

var (
	ErrUnauthorized       = New(http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
	ErrForbidden          = New(http.StatusForbidden, "FORBIDDEN", "forbidden")
	ErrNotFound           = New(http.StatusNotFound, "NOT_FOUND", "not found")
	ErrBadRequest         = New(http.StatusBadRequest, "BAD_REQUEST", "bad request")
	ErrInvalidCredentials = New(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid username or password")
	ErrTokenInvalid       = New(http.StatusUnauthorized, "TOKEN_INVALID", "token is invalid or expired")
	ErrUserExists         = New(http.StatusConflict, "USER_EXISTS", "username already exists")
	ErrUserNotFound       = New(http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	ErrAccountLocked      = New(http.StatusForbidden, "ACCOUNT_LOCKED", "account is locked")
)
