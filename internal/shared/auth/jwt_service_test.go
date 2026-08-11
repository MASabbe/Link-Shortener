package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/config"
	"link-shortener/internal/shared/domain"
)

func TestJWTService(t *testing.T) {
	cfg := config.JWTConfig{
		Secret:           "test-super-secret-key-that-is-long-enough-12345",
		AccessExpiration: 15 * time.Minute,
		Issuer:           "link-shortener-test",
	}
	svc := NewJWTService(cfg)
	userID := uuid.New()
	email := "alice@example.com"
	role := "user"

	t.Run("Generate and validate valid token", func(t *testing.T) {
		tokenStr, exp, err := svc.GenerateAccessToken(userID, email, role)
		require.NoError(t, err)
		assert.NotEmpty(t, tokenStr)
		assert.True(t, exp.After(time.Now()))

		claims, err := svc.ValidateAccessToken(tokenStr)
		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, email, claims.Email)
		assert.Equal(t, role, claims.Role)
		assert.Equal(t, "link-shortener-test", claims.Issuer)
	})

	t.Run("Reject expired token", func(t *testing.T) {
		expiredCfg := config.JWTConfig{
			Secret:           cfg.Secret,
			AccessExpiration: -1 * time.Minute, // already expired
			Issuer:           cfg.Issuer,
		}
		expiredSvc := NewJWTService(expiredCfg)
		tokenStr, _, err := expiredSvc.GenerateAccessToken(userID, email, role)
		require.NoError(t, err)

		_, err = svc.ValidateAccessToken(tokenStr)
		require.Error(t, err)
		var appErr *domain.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, domain.CodeUnauthorized, appErr.Code())
		assert.Contains(t, appErr.Message(), "expired")
	})

	t.Run("Reject token signed with different secret", func(t *testing.T) {
		otherCfg := config.JWTConfig{
			Secret:           "another-different-secret-key-1234567890",
			AccessExpiration: 15 * time.Minute,
			Issuer:           cfg.Issuer,
		}
		otherSvc := NewJWTService(otherCfg)
		tokenStr, _, err := otherSvc.GenerateAccessToken(userID, email, role)
		require.NoError(t, err)

		_, err = svc.ValidateAccessToken(tokenStr)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Invalid or corrupted")
	})

	t.Run("Reject empty token", func(t *testing.T) {
		_, err := svc.ValidateAccessToken("")
		require.Error(t, err)
	})

	t.Run("Reject token with none algorithm", func(t *testing.T) {
		claims := Claims{
			UserID: userID,
			Email:  email,
			Role:   role,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
			},
		}
		unsignedToken := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
		tokenStr, err := unsignedToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
		require.NoError(t, err)

		_, err = svc.ValidateAccessToken(tokenStr)
		require.Error(t, err)
	})
}
