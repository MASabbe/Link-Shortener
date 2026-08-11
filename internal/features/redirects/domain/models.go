package domain

import (
	"time"

	"github.com/google/uuid"
)

// CachedRedirect represents the minimal payload stored in Redis for hot-path redirect resolution.
type CachedRedirect struct {
	ID          uuid.UUID  `json:"id"`
	OriginalURL string     `json:"original_url"`
	IsActive    bool       `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// IsExpired checks if the redirect payload has expired.
func (c *CachedRedirect) IsExpired() bool {
	if c.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*c.ExpiresAt)
}

// ClickEvent represents an asynchronous click analytics payload emitted upon redirect.
type ClickEvent struct {
	URLID     uuid.UUID `json:"url_id"`
	ShortCode string    `json:"short_code"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Referer   string    `json:"referer"`
	ClickedAt time.Time `json:"clicked_at"`
}

// ClickEventMetadata contains request context passed from HTTP handler to use case.
type ClickEventMetadata struct {
	IPAddress string
	UserAgent string
	Referer   string
}
