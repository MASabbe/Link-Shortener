package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"link-shortener/internal/features/apikeys/domain"
)

func BenchmarkAuth_APIKey_Validate(b *testing.B) {
	repo := newMockAPIKeyRepo()
	uc := NewAPIKeyUseCase(repo)

	rawKey := "ls_live_a1b2c3d4e5f6g7h81122334455667788"
	keyHash := domain.HashKey(rawKey)

	apiKey := &domain.APIKey{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		KeyPrefix: "ls_live_a1b2c3",
		KeyHash:   keyHash,
		IsActive:  true,
	}
	repo.keys[apiKey.ID] = apiKey

	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = uc.ValidateKey(ctx, rawKey)
	}
}
