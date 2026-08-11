package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	apikeysDomain "link-shortener/internal/features/apikeys/domain"
	"link-shortener/internal/shared/auth"
	"link-shortener/internal/shared/domain"
)

type mockAPIKeyValidator struct {
	validKeys map[string]*apikeysDomain.APIKey
	touched   map[uuid.UUID]bool
}

func newMockAPIKeyValidator() *mockAPIKeyValidator {
	return &mockAPIKeyValidator{
		validKeys: make(map[string]*apikeysDomain.APIKey),
		touched:   make(map[uuid.UUID]bool),
	}
}

func (m *mockAPIKeyValidator) ValidateKey(ctx context.Context, rawKey string) (*apikeysDomain.APIKey, error) {
	k, exists := m.validKeys[rawKey]
	if !exists || !k.IsValid() {
		return nil, domain.NewUnauthorizedError("Invalid or inactive API key")
	}
	return k, nil
}

func (m *mockAPIKeyValidator) TouchKeyUsage(ctx context.Context, id uuid.UUID) {
	m.touched[id] = true
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtCfg := config.JWTConfig{
		Secret:           "test-secret-key-32-chars-long-123456789",
		AccessExpiration: 15 * time.Minute,
		Issuer:           "link-shortener",
	}
	jwtService := auth.NewJWTService(jwtCfg)

	userID := uuid.New()
	email := "user@example.com"
	role := "user"
	validToken, _, err := jwtService.GenerateAccessToken(userID, email, role)
	require.NoError(t, err)

	apiValidator := newMockAPIKeyValidator()
	apiKeyID := uuid.New()
	rawAPIKey := "ls_live_11223344556677889900aabbccddeeff"
	apiValidator.validKeys[rawAPIKey] = &apikeysDomain.APIKey{
		ID:        apiKeyID,
		UserID:    userID,
		KeyPrefix: "ls_live_112233",
		IsActive:  true,
	}

	setupRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(RequestID(nil))
		protected := r.Group("/protected")
		protected.Use(Auth(jwtService, apiValidator))
		protected.GET("/test", func(c *gin.Context) {
			id, err := GetAuthUserID(c)
			if err != nil {
				JSONError(c, err)
				return
			}
			userEmail := GetAuthUserEmail(c)
			userRole := GetAuthUserRole(c)
			authMethod := GetAuthMethod(c)
			keyID := GetAPIKeyID(c)

			respData := gin.H{
				"id":          id.String(),
				"email":       userEmail,
				"role":        userRole,
				"auth_method": authMethod,
			}
			if keyID != nil {
				respData["api_key_id"] = keyID.String()
			}
			JSONSuccess(c, respData)
		})
		return r
	}

	t.Run("Missing Authorization Header and X-API-Key", func(t *testing.T) {
		r := setupRouter()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected/test", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		var resp ErrorEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, domain.CodeUnauthorized, resp.Error.Code)
	})

	t.Run("Valid JWT Token Authenticated Successfully", func(t *testing.T) {
		r := setupRouter()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected/test", nil)
		req.Header.Set("Authorization", "Bearer "+validToken)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)

		dataMap, ok := resp.Data.(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, userID.String(), dataMap["id"])
		assert.Equal(t, email, dataMap["email"])
		assert.Equal(t, "jwt", dataMap["auth_method"])
	})

	t.Run("Valid API Key via X-API-Key Header", func(t *testing.T) {
		r := setupRouter()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected/test", nil)
		req.Header.Set("X-API-Key", rawAPIKey)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)

		dataMap, ok := resp.Data.(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, userID.String(), dataMap["id"])
		assert.Equal(t, "api_key", dataMap["auth_method"])
		assert.Equal(t, apiKeyID.String(), dataMap["api_key_id"])
		assert.True(t, apiValidator.touched[apiKeyID])
	})

	t.Run("Valid API Key via Authorization: Bearer Header", func(t *testing.T) {
		r := setupRouter()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/protected/test", nil)
		req.Header.Set("Authorization", "Bearer "+rawAPIKey)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp ResponseEnvelope
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.True(t, resp.Success)

		dataMap, ok := resp.Data.(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, "api_key", dataMap["auth_method"])
	})
}
