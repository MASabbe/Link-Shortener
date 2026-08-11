package dto

import (
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/apikeys/domain"
)

// CreateAPIKeyResponse includes the raw plaintext API key (only returned once).
type CreateAPIKeyResponse struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	KeyPrefix string     `json:"key_prefix"`
	RawKey    string     `json:"raw_key"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// APIKeyResponse represents a safe, masked view of an existing API key.
type APIKeyResponse struct {
	ID           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	KeyPrefix    string     `json:"key_prefix"`
	Scopes       []string   `json:"scopes"`
	RateLimitRPM int        `json:"rate_limit_rpm"`
	IsActive     bool       `json:"is_active"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ToCreateAPIKeyResponse maps domain GeneratedKey to CreateAPIKeyResponse.
func ToCreateAPIKeyResponse(gk *domain.GeneratedKey) CreateAPIKeyResponse {
	return CreateAPIKeyResponse{
		ID:        gk.Key.ID,
		Name:      gk.Key.Name,
		KeyPrefix: gk.Key.KeyPrefix,
		RawKey:    gk.RawKey,
		Scopes:    gk.Key.Scopes,
		ExpiresAt: gk.Key.ExpiresAt,
		CreatedAt: gk.Key.CreatedAt,
	}
}

// ToAPIKeyResponse maps domain APIKey to safe APIKeyResponse.
func ToAPIKeyResponse(k domain.APIKey) APIKeyResponse {
	return APIKeyResponse{
		ID:           k.ID,
		Name:         k.Name,
		KeyPrefix:    k.KeyPrefix,
		Scopes:       k.Scopes,
		RateLimitRPM: k.RateLimitRPM,
		IsActive:     k.IsActive,
		ExpiresAt:    k.ExpiresAt,
		LastUsedAt:   k.LastUsedAt,
		CreatedAt:    k.CreatedAt,
	}
}

// ToAPIKeyResponseList maps a slice of domain APIKeys.
func ToAPIKeyResponseList(keys []domain.APIKey) []APIKeyResponse {
	result := make([]APIKeyResponse, len(keys))
	for i, k := range keys {
		result[i] = ToAPIKeyResponse(k)
	}
	return result
}
