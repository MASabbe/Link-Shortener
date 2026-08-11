package dto

import (
	"time"

	"github.com/google/uuid"
	"link-shortener/internal/features/analytics/domain"
	sharedDomain "link-shortener/internal/shared/domain"
)

// ClickDetailResponse represents a single detailed click event.
type ClickDetailResponse struct {
	ID            int64     `json:"id"`
	ClickedAt     time.Time `json:"clicked_at"`
	IPHash        string    `json:"ip_hash"`
	CountryCode   string    `json:"country_code,omitempty"`
	City          string    `json:"city,omitempty"`
	Browser       string    `json:"browser,omitempty"`
	OS            string    `json:"os,omitempty"`
	DeviceType    string    `json:"device_type,omitempty"`
	Referer       string    `json:"referer,omitempty"`
	RefererDomain string    `json:"referer_domain,omitempty"`
	RequestID     string    `json:"request_id,omitempty"`
}

// ToClickDetailResponse maps domain ClickEvent to ClickDetailResponse.
func ToClickDetailResponse(e domain.ClickEvent) ClickDetailResponse {
	return ClickDetailResponse{
		ID:            e.ID,
		ClickedAt:     e.ClickedAt,
		IPHash:        e.IPHash,
		CountryCode:   e.CountryCode,
		City:          e.City,
		Browser:       e.Browser,
		OS:            e.OS,
		DeviceType:    e.DeviceType,
		Referer:       e.Referer,
		RefererDomain: e.RefererDomain,
		RequestID:     e.RequestID,
	}
}

// ToClickDetailResponseList maps a slice of domain ClickEvents.
func ToClickDetailResponseList(events []domain.ClickEvent) []ClickDetailResponse {
	result := make([]ClickDetailResponse, len(events))
	for i, e := range events {
		result[i] = ToClickDetailResponse(e)
	}
	return result
}

// PaginatedClicksResponse represents paginated click history.
type PaginatedClicksResponse struct {
	Clicks     []ClickDetailResponse           `json:"clicks"`
	Pagination sharedDomain.PaginationMetadata `json:"pagination"`
}

// AnalyticsSummaryResponse represents the high-level metrics summary.
type AnalyticsSummaryResponse struct {
	URLID          uuid.UUID                `json:"url_id"`
	TotalClicks    int64                    `json:"total_clicks"`
	UniqueVisitors int64                    `json:"unique_visitors"`
	TopReferrers   []domain.TopItem         `json:"top_referrers"`
	TopCountries   []domain.TopItem         `json:"top_countries"`
	TopDevices     []domain.TopItem         `json:"top_devices"`
	TopBrowsers    []domain.TopItem         `json:"top_browsers"`
	TopOS          []domain.TopItem         `json:"top_os"`
	TimeSeries     []domain.TimeSeriesPoint `json:"time_series"`
}

// ToAnalyticsSummaryResponse maps domain AnalyticsSummary.
func ToAnalyticsSummaryResponse(s *domain.AnalyticsSummary) AnalyticsSummaryResponse {
	return AnalyticsSummaryResponse{
		URLID:          s.URLID,
		TotalClicks:    s.TotalClicks,
		UniqueVisitors: s.UniqueVisitors,
		TopReferrers:   s.TopReferrers,
		TopCountries:   s.TopCountries,
		TopDevices:     s.TopDevices,
		TopBrowsers:    s.TopBrowsers,
		TopOS:          s.TopOS,
		TimeSeries:     s.TimeSeries,
	}
}
