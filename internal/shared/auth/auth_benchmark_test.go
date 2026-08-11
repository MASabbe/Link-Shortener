package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/config"
)

func BenchmarkAuth_JWT_Validate(b *testing.B) {
	jwtCfg := config.JWTConfig{
		Secret:           "test-secret-key-32-chars-long-123456789",
		AccessExpiration: 15 * time.Minute,
		Issuer:           "link-shortener",
	}
	jwtService := NewJWTService(jwtCfg)

	userID := uuid.New()
	email := "bench@example.com"
	role := "user"
	validToken, _, _ := jwtService.GenerateAccessToken(userID, email, role)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = jwtService.ValidateAccessToken(validToken)
	}
}
