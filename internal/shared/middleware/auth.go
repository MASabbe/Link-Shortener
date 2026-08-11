package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apikeysDomain "link-shortener/internal/features/apikeys/domain"
	"link-shortener/internal/shared/auth"
	"link-shortener/internal/shared/domain"
)

const (
	// ContextKeyUserID is the key used to store the authenticated user ID in gin.Context.
	ContextKeyUserID = "auth_user_id"
	// ContextKeyUserEmail is the key used to store the authenticated user email in gin.Context.
	ContextKeyUserEmail = "auth_user_email"
	// ContextKeyUserRole is the key used to store the authenticated user role in gin.Context.
	ContextKeyUserRole = "auth_user_role"
	// ContextKeyAuthMethod indicates whether the request was authenticated via "jwt" or "api_key".
	ContextKeyAuthMethod = "auth_method"
	// ContextKeyAPIKeyID holds the APIKey UUID if authenticated via API key.
	ContextKeyAPIKeyID = "auth_api_key_id"
)

type userContextKey struct{}

// AuthUserContext holds authenticated identity values for standard context.Context.
type AuthUserContext struct {
	UserID     uuid.UUID
	Email      string
	Role       string
	AuthMethod string
	APIKeyID   *uuid.UUID
}

// APIKeyValidator abstracts API key validation for middleware.
type APIKeyValidator interface {
	ValidateKey(ctx context.Context, rawKey string) (*apikeysDomain.APIKey, error)
	TouchKeyUsage(ctx context.Context, id uuid.UUID)
}

// Auth creates a Gin middleware that accepts both JWT tokens and API keys transparently.
func Auth(tokenService auth.TokenService, apiKeyValidator APIKeyValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Check for dedicated X-API-Key header
		apiKeyHeader := strings.TrimSpace(c.GetHeader("X-API-Key"))
		if apiKeyHeader != "" {
			if apiKeyValidator == nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorEnvelope{
					Success: false,
					Error: ErrorDetail{
						Code:    domain.CodeUnauthorized,
						Message: "API key authentication is not supported",
					},
					RequestID: GetRequestID(c),
				})
				return
			}
			key, err := apiKeyValidator.ValidateKey(c.Request.Context(), apiKeyHeader)
			if err != nil {
				JSONError(c, err)
				c.Abort()
				return
			}
			setAPIKeyIdentity(c, key, apiKeyValidator)
			c.Next()
			return
		}

		// 2. Check Authorization header (Bearer <jwt> or Bearer <ls_live_...>)
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorEnvelope{
				Success: false,
				Error: ErrorDetail{
					Code:    domain.CodeUnauthorized,
					Message: "Authorization header or X-API-Key is required",
				},
				RequestID: GetRequestID(c),
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorEnvelope{
				Success: false,
				Error: ErrorDetail{
					Code:    domain.CodeUnauthorized,
					Message: "Authorization header must be formatted as: Bearer <token>",
				},
				RequestID: GetRequestID(c),
			})
			return
		}

		tokenStr := strings.TrimSpace(parts[1])

		// Distinguish API key from JWT by prefix
		if strings.HasPrefix(tokenStr, apikeysDomain.APIKeyPrefixLive) {
			if apiKeyValidator == nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorEnvelope{
					Success: false,
					Error: ErrorDetail{
						Code:    domain.CodeUnauthorized,
						Message: "API key authentication is not supported",
					},
					RequestID: GetRequestID(c),
				})
				return
			}
			key, err := apiKeyValidator.ValidateKey(c.Request.Context(), tokenStr)
			if err != nil {
				JSONError(c, err)
				c.Abort()
				return
			}
			setAPIKeyIdentity(c, key, apiKeyValidator)
			c.Next()
			return
		}

		// Fallback to JWT Access Token verification
		if tokenService == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorEnvelope{
				Success: false,
				Error: ErrorDetail{
					Code:    domain.CodeUnauthorized,
					Message: "JWT authentication is not configured",
				},
				RequestID: GetRequestID(c),
			})
			return
		}

		claims, err := tokenService.ValidateAccessToken(tokenStr)
		if err != nil {
			JSONError(c, err)
			c.Abort()
			return
		}

		// Set JWT identity in Gin Context
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUserEmail, claims.Email)
		c.Set(ContextKeyUserRole, claims.Role)
		c.Set(ContextKeyAuthMethod, "jwt")

		userCtx := AuthUserContext{
			UserID:     claims.UserID,
			Email:      claims.Email,
			Role:       claims.Role,
			AuthMethod: "jwt",
		}
		ctx := context.WithValue(c.Request.Context(), userContextKey{}, userCtx)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func setAPIKeyIdentity(c *gin.Context, key *apikeysDomain.APIKey, validator APIKeyValidator) {
	c.Set(ContextKeyUserID, key.UserID)
	c.Set(ContextKeyUserRole, "api_client")
	c.Set(ContextKeyAuthMethod, "api_key")
	c.Set(ContextKeyAPIKeyID, key.ID)

	validator.TouchKeyUsage(c.Request.Context(), key.ID)

	keyID := key.ID
	userCtx := AuthUserContext{
		UserID:     key.UserID,
		Role:       "api_client",
		AuthMethod: "api_key",
		APIKeyID:   &keyID,
	}
	ctx := context.WithValue(c.Request.Context(), userContextKey{}, userCtx)
	c.Request = c.Request.WithContext(ctx)
}

// GetAuthUserID extracts the authenticated user UUID from gin.Context.
func GetAuthUserID(c *gin.Context) (uuid.UUID, error) {
	val, exists := c.Get(ContextKeyUserID)
	if !exists {
		return uuid.Nil, domain.NewUnauthorizedError("Authentication required")
	}
	id, ok := val.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, domain.NewUnauthorizedError("Invalid user session")
	}
	return id, nil
}

// GetAuthUserEmail extracts the authenticated user email from gin.Context.
func GetAuthUserEmail(c *gin.Context) string {
	if val, exists := c.Get(ContextKeyUserEmail); exists {
		if email, ok := val.(string); ok {
			return email
		}
	}
	return ""
}

// GetAuthUserRole extracts the authenticated user role from gin.Context.
func GetAuthUserRole(c *gin.Context) string {
	if val, exists := c.Get(ContextKeyUserRole); exists {
		if role, ok := val.(string); ok {
			return role
		}
	}
	return ""
}

// GetAuthMethod returns "jwt" or "api_key".
func GetAuthMethod(c *gin.Context) string {
	if val, exists := c.Get(ContextKeyAuthMethod); exists {
		if m, ok := val.(string); ok {
			return m
		}
	}
	return ""
}

// GetAPIKeyID returns the APIKey UUID if authenticated with an API key.
func GetAPIKeyID(c *gin.Context) *uuid.UUID {
	if val, exists := c.Get(ContextKeyAPIKeyID); exists {
		if id, ok := val.(uuid.UUID); ok {
			return &id
		}
	}
	return nil
}
