package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// AnalyticsRepository defines data persistence operations for raw click events and aggregates.
type AnalyticsRepository interface {
	BatchInsert(ctx context.Context, events []ClickEvent) error
	ListClicks(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, limit, offset int) ([]ClickEvent, int64, error)
	GetSummary(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, interval string) (*AnalyticsSummary, error)
}

// ClickEventMessage is the lightweight decoupled payload transmitted over event streams.
type ClickEventMessage struct {
	URLID       uuid.UUID `json:"url_id"`
	ShortCode   string    `json:"short_code"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
	Referer     string    `json:"referer"`
	CountryCode string    `json:"country_code"`
	RequestID   string    `json:"request_id"`
	ClickedAt   time.Time `json:"clicked_at"`
}
