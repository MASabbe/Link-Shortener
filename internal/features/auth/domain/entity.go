package domain

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a persistent refresh token session entity.
type RefreshToken struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	TokenHash  string     `json:"-"`
	DeviceInfo string     `json:"device_info,omitempty"`
	IPAddress  string     `json:"ip_address,omitempty"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// IsActive returns true if the token is unrevoked and has not expired.
func (r *RefreshToken) IsActive() bool {
	if r.RevokedAt != nil {
		return false
	}
	return time.Now().UTC().Before(r.ExpiresAt)
}
