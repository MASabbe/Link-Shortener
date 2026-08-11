package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	APIKeyPrefixLive = "ls_live_"
	DefaultKeyLength = 32
)

// APIKey represents the database model for client API keys.
type APIKey struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	Name         string     `json:"name"`
	KeyPrefix    string     `json:"key_prefix"`
	KeyHash      string     `json:"-"`
	Scopes       []string   `json:"scopes"`
	RateLimitRPM int        `json:"rate_limit_rpm"`
	IsActive     bool       `json:"is_active"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// GeneratedKey wraps the persisted APIKey and the raw secret returned ONLY once to the client upon creation.
type GeneratedKey struct {
	Key    *APIKey `json:"key"`
	RawKey string  `json:"raw_key"`
}

// GenerateAPIKey creates a cryptographically secure random API key with format ls_live_<secret>.
func GenerateAPIKey(name string, userID uuid.UUID, scopes []string, expiresAt *time.Time) (*GeneratedKey, error) {
	bytes := make([]byte, DefaultKeyLength)
	if _, err := rand.Read(bytes); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}

	secret := hex.EncodeToString(bytes)
	rawKey := APIKeyPrefixLive + secret
	prefix := rawKey[:14] // "ls_live_" + 6 hex chars for identification

	hash := HashKey(rawKey)

	if len(scopes) == 0 {
		scopes = []string{"urls:read", "urls:write"}
	}

	now := time.Now().UTC()
	apiKey := &APIKey{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         name,
		KeyPrefix:    prefix,
		KeyHash:      hash,
		Scopes:       scopes,
		RateLimitRPM: 60,
		IsActive:     true,
		ExpiresAt:    expiresAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return &GeneratedKey{
		Key:    apiKey,
		RawKey: rawKey,
	}, nil
}

// HashKey produces a SHA-256 hex digest of a raw API key.
func HashKey(rawKey string) string {
	sum := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(sum[:])
}

// IsValid checks if the API key is active and not expired.
func (k *APIKey) IsValid() bool {
	if !k.IsActive {
		return false
	}
	if k.ExpiresAt != nil && time.Now().UTC().After(*k.ExpiresAt) {
		return false
	}
	return true
}
