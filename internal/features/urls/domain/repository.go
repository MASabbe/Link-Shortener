package domain

import (
	"context"

	"github.com/google/uuid"
)

// URLRepository defines the data access contract for ShortURL operations.
type URLRepository interface {
	Create(ctx context.Context, url *ShortURL) error
	GetByID(ctx context.Context, id uuid.UUID) (*ShortURL, error)
	GetByShortCode(ctx context.Context, shortCode string) (*ShortURL, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int, search string) ([]*ShortURL, int64, error)
	Update(ctx context.Context, url *ShortURL) error
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ExistsByShortCode(ctx context.Context, shortCode string) (bool, error)
}
