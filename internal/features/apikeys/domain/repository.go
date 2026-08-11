package domain

import (
	"context"

	"github.com/google/uuid"
)

// APIKeyRepository defines data persistence operations for API keys.
type APIKeyRepository interface {
	Create(ctx context.Context, key *APIKey) error
	GetByID(ctx context.Context, id, userID uuid.UUID) (*APIKey, error)
	GetByHash(ctx context.Context, keyHash string) (*APIKey, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]APIKey, error)
	Revoke(ctx context.Context, id, userID uuid.UUID) error
	TouchLastUsed(ctx context.Context, id uuid.UUID) error
}
