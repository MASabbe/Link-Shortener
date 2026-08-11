package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAPIKey(t *testing.T) {
	userID := uuid.New()
	future := time.Now().UTC().Add(24 * time.Hour)

	gk, err := GenerateAPIKey("Production CLI", userID, []string{"urls:read", "urls:write"}, &future)
	require.NoError(t, err)
	require.NotNil(t, gk)

	assert.True(t, strings.HasPrefix(gk.RawKey, APIKeyPrefixLive))
	assert.Len(t, gk.RawKey, 72) // 8 ("ls_live_") + 64 hex chars
	assert.Equal(t, gk.RawKey[:14], gk.Key.KeyPrefix)
	assert.Equal(t, HashKey(gk.RawKey), gk.Key.KeyHash)
	assert.True(t, gk.Key.IsValid())
}

func TestAPIKey_IsValid(t *testing.T) {
	t.Run("Active and not expired", func(t *testing.T) {
		future := time.Now().UTC().Add(1 * time.Hour)
		k := APIKey{IsActive: true, ExpiresAt: &future}
		assert.True(t, k.IsValid())
	})

	t.Run("Inactive key", func(t *testing.T) {
		k := APIKey{IsActive: false}
		assert.False(t, k.IsValid())
	})

	t.Run("Expired key", func(t *testing.T) {
		past := time.Now().UTC().Add(-1 * time.Hour)
		k := APIKey{IsActive: true, ExpiresAt: &past}
		assert.False(t, k.IsValid())
	})
}
