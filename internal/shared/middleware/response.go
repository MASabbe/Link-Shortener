package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

// ResponseEnvelope represents the standard API success envelope.
type ResponseEnvelope struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Metadata  interface{} `json:"metadata,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// ErrorDetail represents the error object in an error response.
type ErrorDetail struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// ErrorEnvelope represents the standard API error envelope.
type ErrorEnvelope struct {
	Success   bool        `json:"success"`
	Error     ErrorDetail `json:"error"`
	RequestID string      `json:"request_id,omitempty"`
}

// JSONSuccess writes a successful 200 OK JSON response.
func JSONSuccess(c *gin.Context, data interface{}) {
	reqID := GetRequestID(c)
	c.JSON(http.StatusOK, ResponseEnvelope{
		Success:   true,
		Data:      data,
		RequestID: reqID,
	})
}

// JSONCreated writes a successful 201 Created JSON response.
func JSONCreated(c *gin.Context, data interface{}) {
	reqID := GetRequestID(c)
	c.JSON(http.StatusCreated, ResponseEnvelope{
		Success:   true,
		Data:      data,
		RequestID: reqID,
	})
}

// JSONSuccessWithMeta writes a successful 200 OK response with pagination metadata.
func JSONSuccessWithMeta(c *gin.Context, data interface{}, metadata interface{}) {
	reqID := GetRequestID(c)
	c.JSON(http.StatusOK, ResponseEnvelope{
		Success:   true,
		Data:      data,
		Metadata:  metadata,
		RequestID: reqID,
	})
}

// JSONNoContent writes a 204 No Content response.
func JSONNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// JSONError translates any error into the standard API error envelope.
func JSONError(c *gin.Context, err error) {
	reqID := GetRequestID(c)
	log := logger.FromContext(c.Request.Context())

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		if appErr.HTTPStatus() >= 500 {
			log.Error(appErr.InternalErr, "Internal server error occurred", map[string]interface{}{
				"request_id": reqID,
				"path":       c.Request.URL.Path,
				"code":       appErr.Code(),
			})
		}

		c.JSON(appErr.HTTPStatus(), ErrorEnvelope{
			Success: false,
			Error: ErrorDetail{
				Code:    appErr.Code(),
				Message: appErr.Message(),
				Details: appErr.Details(),
			},
			RequestID: reqID,
		})
		return
	}

	// Unhandled generic error
	log.Error(err, "Unhandled server error", map[string]interface{}{
		"request_id": reqID,
		"path":       c.Request.URL.Path,
	})

	c.JSON(http.StatusInternalServerError, ErrorEnvelope{
		Success: false,
		Error: ErrorDetail{
			Code:    domain.CodeInternalServerError,
			Message: "An unexpected internal server error occurred",
		},
		RequestID: reqID,
	})
}
