package domain

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppError_Mapping(t *testing.T) {
	t.Run("Validation Error", func(t *testing.T) {
		err := NewValidationError("Email is invalid", map[string]string{"field": "email"})
		assert.Equal(t, http.StatusBadRequest, err.HTTPStatus())
		assert.Equal(t, CodeInvalidInput, err.Code())
		assert.Equal(t, "Email is invalid", err.Message())
		assert.NotNil(t, err.Details())
	})

	t.Run("Unauthorized Error", func(t *testing.T) {
		err := NewUnauthorizedError("")
		assert.Equal(t, http.StatusUnauthorized, err.HTTPStatus())
		assert.Equal(t, CodeUnauthorized, err.Code())
		assert.Contains(t, err.Message(), "Authentication required")
	})

	t.Run("Forbidden Error", func(t *testing.T) {
		err := NewForbiddenError("Access denied")
		assert.Equal(t, http.StatusForbidden, err.HTTPStatus())
		assert.Equal(t, CodeForbidden, err.Code())
		assert.Equal(t, "Access denied", err.Message())
	})

	t.Run("Not Found Error", func(t *testing.T) {
		err := NewNotFoundError("")
		assert.Equal(t, http.StatusNotFound, err.HTTPStatus())
		assert.Equal(t, CodeNotFound, err.Code())
	})

	t.Run("Conflict Error", func(t *testing.T) {
		err := NewConflictError("Alias is already taken")
		assert.Equal(t, http.StatusConflict, err.HTTPStatus())
		assert.Equal(t, CodeConflict, err.Code())
	})

	t.Run("Rate Limit Error", func(t *testing.T) {
		err := NewRateLimitError(60)
		assert.Equal(t, http.StatusTooManyRequests, err.HTTPStatus())
		assert.Equal(t, CodeRateLimitExceeded, err.Code())
		assert.Equal(t, map[string]interface{}{"retry_after_seconds": 60}, err.Details())
	})

	t.Run("Internal Error & Unwrap", func(t *testing.T) {
		rootErr := errors.New("database connection refused")
		err := NewInternalError(rootErr)
		assert.Equal(t, http.StatusInternalServerError, err.HTTPStatus())
		assert.Equal(t, CodeInternalServerError, err.Code())
		assert.Equal(t, "An unexpected internal error occurred", err.Message())
		assert.True(t, errors.Is(err, rootErr))
	})
}
