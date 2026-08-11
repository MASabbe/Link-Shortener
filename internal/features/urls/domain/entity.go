package domain

import (
	"time"

	"github.com/google/uuid"
)

// ShortURL represents a shortened link domain entity.
type ShortURL struct {
	ID          uuid.UUID  `json:"id"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	OriginalURL string     `json:"original_url"`
	ShortCode   string     `json:"short_code"`
	Title       string     `json:"title,omitempty"`
	IsCustom    bool       `json:"is_custom"`
	IsActive    bool       `json:"is_active"`
	ClicksCount int64      `json:"clicks_count"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// IsExpired checks if the URL has passed its expiration timestamp.
func (u *ShortURL) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*u.ExpiresAt)
}

// CanRedirect returns true if the URL is active, not deleted, and not expired.
func (u *ShortURL) CanRedirect() bool {
	if !u.IsActive || u.DeletedAt != nil {
		return false
	}
	return !u.IsExpired()
}
