package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/apikeys/domain"
	"link-shortener/internal/features/apikeys/dto"
	sharedDomain "link-shortener/internal/shared/domain"
)

type mockAPIKeyRepo struct {
	keys map[uuid.UUID]*domain.APIKey
}

func newMockAPIKeyRepo() *mockAPIKeyRepo {
	return &mockAPIKeyRepo{keys: make(map[uuid.UUID]*domain.APIKey)}
}

func (m *mockAPIKeyRepo) Create(ctx context.Context, key *domain.APIKey) error {
	m.keys[key.ID] = key
	return nil
}

func (m *mockAPIKeyRepo) GetByID(ctx context.Context, id, userID uuid.UUID) (*domain.APIKey, error) {
	k, exists := m.keys[id]
	if !exists || k.UserID != userID {
		return nil, sharedDomain.NewNotFoundError("API key not found")
	}
	return k, nil
}

func (m *mockAPIKeyRepo) GetByHash(ctx context.Context, keyHash string) (*domain.APIKey, error) {
	for _, k := range m.keys {
		if k.KeyHash == keyHash && k.IsActive {
			return k, nil
		}
	}
	return nil, sharedDomain.NewUnauthorizedError("Invalid or inactive API key")
}

func (m *mockAPIKeyRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]domain.APIKey, error) {
	var result []domain.APIKey
	for _, k := range m.keys {
		if k.UserID == userID {
			result = append(result, *k)
		}
	}
	return result, nil
}

func (m *mockAPIKeyRepo) Revoke(ctx context.Context, id, userID uuid.UUID) error {
	k, exists := m.keys[id]
	if !exists || k.UserID != userID || !k.IsActive {
		return sharedDomain.NewNotFoundError("API key not found or already revoked")
	}
	k.IsActive = false
	return nil
}

func (m *mockAPIKeyRepo) TouchLastUsed(ctx context.Context, id uuid.UUID) error {
	if k, exists := m.keys[id]; exists {
		now := time.Now().UTC()
		k.LastUsedAt = &now
	}
	return nil
}

func TestAPIKeyUseCase(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := newMockAPIKeyRepo()
	uc := NewAPIKeyUseCase(repo)

	var createdRawKey string
	var createdKeyID uuid.UUID

	t.Run("Create API Key", func(t *testing.T) {
		req := dto.CreateAPIKeyRequest{
			Name:   "CI/CD Runner",
			Scopes: []string{"urls:write"},
		}
		resp, err := uc.CreateAPIKey(ctx, userID, req)
		require.NoError(t, err)
		assert.Equal(t, "CI/CD Runner", resp.Name)
		assert.NotEmpty(t, resp.RawKey)
		assert.Equal(t, resp.RawKey[:14], resp.KeyPrefix)

		createdRawKey = resp.RawKey
		createdKeyID = resp.ID

		// Verify that the secret was hashed in the repository
		stored := repo.keys[resp.ID]
		assert.NotEqual(t, createdRawKey, stored.KeyHash)
		assert.Equal(t, domain.HashKey(createdRawKey), stored.KeyHash)
	})

	t.Run("List API Keys (Raw key must NOT be present)", func(t *testing.T) {
		keys, err := uc.ListAPIKeys(ctx, userID)
		require.NoError(t, err)
		assert.Len(t, keys, 1)
		assert.Equal(t, "CI/CD Runner", keys[0].Name)
		assert.Equal(t, createdRawKey[:14], keys[0].KeyPrefix)
	})

	t.Run("Validate Valid API Key", func(t *testing.T) {
		key, err := uc.ValidateKey(ctx, createdRawKey)
		require.NoError(t, err)
		assert.Equal(t, createdKeyID, key.ID)
		assert.True(t, key.IsActive)
	})

	t.Run("Validate Invalid Format", func(t *testing.T) {
		_, err := uc.ValidateKey(ctx, "invalid_prefix_secret")
		require.Error(t, err)
	})

	t.Run("Revoke API Key and Validate Fails", func(t *testing.T) {
		err := uc.RevokeAPIKey(ctx, createdKeyID, userID)
		require.NoError(t, err)

		_, err = uc.ValidateKey(ctx, createdRawKey)
		require.Error(t, err)
	})
}
