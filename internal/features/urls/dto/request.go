package dto

import (
	"time"
)

// CreateShortURLRequest represents the payload for shortening a new destination URL.
type CreateShortURLRequest struct {
	OriginalURL string     `json:"original_url" binding:"required"`
	CustomAlias string     `json:"custom_alias,omitempty"`
	Title       string     `json:"title,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// UpdateShortURLRequest represents the payload for updating an existing URL.
type UpdateShortURLRequest struct {
	OriginalURL *string    `json:"original_url,omitempty"`
	Title       *string    `json:"title,omitempty"`
	IsActive    *bool      `json:"is_active,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// ListURLsQuery represents query parameters for user URLs listing.
type ListURLsQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"per_page,default=20"`
	Search  string `form:"search"`
}
