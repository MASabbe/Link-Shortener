package crypto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPassword_HashAndCheck(t *testing.T) {
	password := "SecureP@ssw0rd123!"

	hash, err := HashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)

	// Correct password matches
	assert.True(t, CheckPassword(password, hash))

	// Wrong password fails
	assert.False(t, CheckPassword("WrongP@ssw0rd!", hash))

	// Empty password fails
	_, err = HashPassword("")
	assert.Error(t, err)

	// Excessive length password (>72 bytes) fails
	longPass := string(make([]byte, 80))
	_, err = HashPassword(longPass)
	assert.Error(t, err)
}

func TestToken_GenerationAndHash(t *testing.T) {
	token1, err := GenerateSecureToken(32)
	require.NoError(t, err)
	assert.NotEmpty(t, token1)

	token2, err := GenerateSecureToken(32)
	require.NoError(t, err)
	assert.NotEqual(t, token1, token2)

	hash1 := HashToken(token1)
	hash2 := HashToken(token2)

	assert.Len(t, hash1, 64) // SHA-256 hex string is 64 characters
	assert.NotEqual(t, hash1, hash2)
	assert.Equal(t, hash1, HashToken(token1)) // Deterministic hash
}
