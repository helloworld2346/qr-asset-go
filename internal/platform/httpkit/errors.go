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

// With returns a copy of the error with a new code and message.
func (e *AppError) With(code, message string) *AppError {
	return &AppError{Status: e.Status, Code: code, Message: message, Fields: e.Fields}
}

// WithFields returns a copy of the error with per-field details attached.
func (e *AppError) WithFields(fields map[string]string) *AppError {
	return &AppError{Status: e.Status, Code: e.Code, Message: e.Message, Fields: fields}
}

var (
	ErrUnauthorized       = New(http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
	ErrForbidden          = New(http.StatusForbidden, "FORBIDDEN", "forbidden")
	ErrNotFound           = New(http.StatusNotFound, "NOT_FOUND", "not found")
	ErrBadRequest         = New(http.StatusBadRequest, "BAD_REQUEST", "bad request")
	ErrConflict           = New(http.StatusConflict, "CONFLICT", "conflict")
	ErrInvalidCredentials = New(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid username or password")
	ErrTokenInvalid       = New(http.StatusUnauthorized, "TOKEN_INVALID", "token is invalid or expired")
	ErrUserExists         = New(http.StatusConflict, "USER_EXISTS", "username already exists")
	ErrUserNotFound       = New(http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	ErrAccountLocked      = New(http.StatusForbidden, "ACCOUNT_LOCKED", "account is locked")
)
