package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// Standard Error Codes
const (
	CodeInvalidInput        = "INVALID_INPUT"
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "RESOURCE_NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeResourceExpired     = "RESOURCE_EXPIRED"
	CodeResourceInactive    = "RESOURCE_INACTIVE"
	CodeRateLimitExceeded   = "RATE_LIMIT_EXCEEDED"
	CodeSSRFBlocked         = "SSRF_DETECTED"
	CodeInternalServerError = "INTERNAL_SERVER_ERROR"
	CodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
)

// Sentinel Domain Errors
var (
	ErrNotFound          = errors.New("resource not found")
	ErrInvalidInput      = errors.New("invalid input data")
	ErrUnauthorized      = errors.New("authentication required or invalid credentials")
	ErrForbidden         = errors.New("insufficient permissions to access this resource")
	ErrConflict          = errors.New("resource already exists")
	ErrResourceExpired   = errors.New("resource has expired")
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrInternal          = errors.New("an internal error occurred")
)

// AppError is an application-level structured domain error.
type AppError struct {
	HTTPStatusCode int         `json:"-"`
	ErrorCode      string      `json:"code"`
	ErrorMessage   string      `json:"message"`
	ErrorDetails   interface{} `json:"details,omitempty"`
	InternalErr    error       `json:"-"`
}

func (e *AppError) Error() string {
	if e.InternalErr != nil {
		return fmt.Sprintf("[%s] %s: %v", e.ErrorCode, e.ErrorMessage, e.InternalErr)
	}
	return fmt.Sprintf("[%s] %s", e.ErrorCode, e.ErrorMessage)
}

func (e *AppError) Unwrap() error {
	return e.InternalErr
}

// HTTPStatus returns the HTTP status code.
func (e *AppError) HTTPStatus() int {
	if e.HTTPStatusCode != 0 {
		return e.HTTPStatusCode
	}
	return http.StatusInternalServerError
}

// Code returns the machine-readable error code.
func (e *AppError) Code() string {
	return e.ErrorCode
}

// Message returns the human-readable error message.
func (e *AppError) Message() string {
	return e.ErrorMessage
}

// Details returns optional extra validation or error details.
func (e *AppError) Details() interface{} {
	return e.ErrorDetails
}

// Helper Constructors

func NewValidationError(message string, details interface{}) *AppError {
	return &AppError{
		HTTPStatusCode: http.StatusBadRequest,
		ErrorCode:      CodeInvalidInput,
		ErrorMessage:   message,
		ErrorDetails:   details,
	}
}

func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "Authentication required or invalid credentials"
	}
	return &AppError{
		HTTPStatusCode: http.StatusUnauthorized,
		ErrorCode:      CodeUnauthorized,
		ErrorMessage:   message,
	}
}

func NewForbiddenError(message string) *AppError {
	if message == "" {
		message = "You do not have permission to perform this action"
	}
	return &AppError{
		HTTPStatusCode: http.StatusForbidden,
		ErrorCode:      CodeForbidden,
		ErrorMessage:   message,
	}
}

func NewNotFoundError(message string) *AppError {
	if message == "" {
		message = "The requested resource was not found"
	}
	return &AppError{
		HTTPStatusCode: http.StatusNotFound,
		ErrorCode:      CodeNotFound,
		ErrorMessage:   message,
	}
}

// IsNotFoundError checks if an error represents a resource not found error.
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.ErrorCode == CodeNotFound
	}
	return errors.Is(err, ErrNotFound)
}

func NewConflictError(message string) *AppError {
	return &AppError{
		HTTPStatusCode: http.StatusConflict,
		ErrorCode:      CodeConflict,
		ErrorMessage:   message,
	}
}

func NewExpiredError(message string) *AppError {
	if message == "" {
		message = "The requested short link has expired"
	}
	return &AppError{
		HTTPStatusCode: http.StatusGone,
		ErrorCode:      CodeResourceExpired,
		ErrorMessage:   message,
	}
}

func NewInactiveError(message string) *AppError {
	if message == "" {
		message = "The requested short link has been disabled"
	}
	return &AppError{
		HTTPStatusCode: http.StatusGone,
		ErrorCode:      CodeResourceInactive,
		ErrorMessage:   message,
	}
}

func NewRateLimitError(retryAfterSeconds int) *AppError {
	return &AppError{
		HTTPStatusCode: http.StatusTooManyRequests,
		ErrorCode:      CodeRateLimitExceeded,
		ErrorMessage:   "Too many requests, please slow down",
		ErrorDetails:   map[string]interface{}{"retry_after_seconds": retryAfterSeconds},
	}
}

func NewSSRFError(message string) *AppError {
	return &AppError{
		HTTPStatusCode: http.StatusUnprocessableEntity,
		ErrorCode:      CodeSSRFBlocked,
		ErrorMessage:   message,
	}
}

func NewInternalError(err error) *AppError {
	return &AppError{
		HTTPStatusCode: http.StatusInternalServerError,
		ErrorCode:      CodeInternalServerError,
		ErrorMessage:   "An unexpected internal error occurred",
		InternalErr:    err,
	}
}
