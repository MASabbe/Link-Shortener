package dto

import "time"

// AnalyticsQuery contains filtering and pagination parameters for analytics endpoints.
type AnalyticsQuery struct {
	StartDate *time.Time `form:"start_date" time_format:"2006-01-02T15:04:05Z07:00"`
	EndDate   *time.Time `form:"end_date" time_format:"2006-01-02T15:04:05Z07:00"`
	Interval  string     `form:"interval,default=day"` // "day" or "hour"
	Page      int        `form:"page,default=1"`
	PerPage   int        `form:"per_page,default=50"`
}
