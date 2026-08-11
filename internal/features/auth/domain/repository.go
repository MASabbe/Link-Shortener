package domain

import (
	"context"

	"github.com/google/uuid"
)

// AuthRepository defines the persistence contract for RefreshToken operations.
type AuthRepository interface {
	SaveRefreshToken(ctx context.Context, token *RefreshToken) error
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error
}
