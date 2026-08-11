package domain

import (
	"time"

	"github.com/google/uuid"
)

// ClickEvent represents a persistent click record in the analytics store.
type ClickEvent struct {
	ID            int64     `json:"id"`
	URLID         uuid.UUID `json:"url_id"`
	ClickedAt     time.Time `json:"clicked_at"`
	IPHash        string    `json:"ip_hash"`
	CountryCode   string    `json:"country_code,omitempty"`
	City          string    `json:"city,omitempty"`
	UserAgent     string    `json:"user_agent,omitempty"`
	Browser       string    `json:"browser,omitempty"`
	OS            string    `json:"os,omitempty"`
	DeviceType    string    `json:"device_type,omitempty"`
	Referer       string    `json:"referer,omitempty"`
	RefererDomain string    `json:"referer_domain,omitempty"`
	RequestID     string    `json:"request_id,omitempty"`
}

// TimeSeriesPoint represents aggregated clicks within a specific time bucket (e.g. day or hour).
type TimeSeriesPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Clicks    int64     `json:"clicks"`
}

// TopItem represents rank-ordered categorical statistics (e.g., top referrers or top countries).
type TopItem struct {
	Name       string  `json:"name"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// AnalyticsSummary represents the aggregated high-level analytics report for a shortened URL.
type AnalyticsSummary struct {
	URLID          uuid.UUID         `json:"url_id"`
	TotalClicks    int64             `json:"total_clicks"`
	UniqueVisitors int64             `json:"unique_visitors"`
	TopReferrers   []TopItem         `json:"top_referrers"`
	TopCountries   []TopItem         `json:"top_countries"`
	TopDevices     []TopItem         `json:"top_devices"`
	TopBrowsers    []TopItem         `json:"top_browsers"`
	TopOS          []TopItem         `json:"top_os"`
	TimeSeries     []TimeSeriesPoint `json:"time_series"`
}
