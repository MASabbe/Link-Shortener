package dto

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/urls/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// ShortURLResponse represents the detailed response for a shortened URL.
type ShortURLResponse struct {
	ID          uuid.UUID  `json:"id"`
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	Title       string     `json:"title,omitempty"`
	IsCustom    bool       `json:"is_custom"`
	IsActive    bool       `json:"is_active"`
	ClicksCount int64      `json:"clicks_count"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ToShortURLResponse maps a domain ShortURL entity to ShortURLResponse DTO.
func ToShortURLResponse(u *domain.ShortURL, baseURL string) ShortURLResponse {
	cleanBase := strings.TrimRight(baseURL, "/")
	fullShortURL := fmt.Sprintf("%s/%s", cleanBase, u.ShortCode)

	return ShortURLResponse{
		ID:          u.ID,
		ShortCode:   u.ShortCode,
		ShortURL:    fullShortURL,
		OriginalURL: u.OriginalURL,
		Title:       u.Title,
		IsCustom:    u.IsCustom,
		IsActive:    u.IsActive,
		ClicksCount: u.ClicksCount,
		ExpiresAt:   u.ExpiresAt,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

// ToShortURLResponseList maps a slice of ShortURLs to ShortURLResponse slice.
func ToShortURLResponseList(urls []*domain.ShortURL, baseURL string) []ShortURLResponse {
	result := make([]ShortURLResponse, len(urls))
	for i, u := range urls {
		result[i] = ToShortURLResponse(u, baseURL)
	}
	return result
}

// PaginatedURLResponse represents a paginated list of short URLs with metadata.
type PaginatedURLResponse struct {
	URLs       []ShortURLResponse            `json:"urls"`
	Pagination sharedDomain.PaginationMetadata `json:"pagination"`
}
