package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"link-shortener/internal/features/analytics/domain"
)

// PostgresAnalyticsRepo implements domain.AnalyticsRepository using PostgreSQL.
type PostgresAnalyticsRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresAnalyticsRepo creates a new PostgresAnalyticsRepo.
func NewPostgresAnalyticsRepo(pool *pgxpool.Pool) *PostgresAnalyticsRepo {
	return &PostgresAnalyticsRepo{pool: pool}
}

// BatchInsert persists a slice of click events in a single atomic transaction and increments URL click counters.
func (r *PostgresAnalyticsRepo) BatchInsert(ctx context.Context, events []domain.ClickEvent) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Batch insert into click_events
	batch := &pgx.Batch{}
	insertQuery := `
		INSERT INTO click_events (
			url_id, clicked_at, ip_hash, country_code, city, user_agent, browser, os, device_type, referer, referer_domain, request_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	urlCounts := make(map[uuid.UUID]int64)

	for _, e := range events {
		batch.Queue(insertQuery,
			e.URLID,
			e.ClickedAt,
			e.IPHash,
			e.CountryCode,
			e.City,
			e.UserAgent,
			e.Browser,
			e.OS,
			e.DeviceType,
			e.Referer,
			e.RefererDomain,
			e.RequestID,
		)
		urlCounts[e.URLID]++
	}

	// 2. Atomically increment total clicks count on urls table
	updateQuery := `UPDATE urls SET clicks_count = clicks_count + $1, updated_at = NOW() WHERE id = $2`
	for urlID, count := range urlCounts {
		batch.Queue(updateQuery, count, urlID)
	}

	br := tx.SendBatch(ctx, batch)
	totalQueued := len(events) + len(urlCounts)
	for i := 0; i < totalQueued; i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return fmt.Errorf("failed executing batch statement %d: %w", i, err)
		}
	}
	if err := br.Close(); err != nil {
		return fmt.Errorf("failed closing batch results: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit analytics batch: %w", err)
	}

	return nil
}

// ListClicks retrieves paginated click events for a specific URL.
func (r *PostgresAnalyticsRepo) ListClicks(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, limit, offset int) ([]domain.ClickEvent, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	var conditions []string
	var args []interface{}
	args = append(args, urlID)
	conditions = append(conditions, fmt.Sprintf("url_id = $%d", len(args)))

	if startTime != nil {
		args = append(args, *startTime)
		conditions = append(conditions, fmt.Sprintf("clicked_at >= $%d", len(args)))
	}
	if endTime != nil {
		args = append(args, *endTime)
		conditions = append(conditions, fmt.Sprintf("clicked_at <= $%d", len(args)))
	}

	whereClause := strings.Join(conditions, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM click_events WHERE %s", whereClause)
	var totalCount int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("failed to count click events: %w", err)
	}

	listArgs := append(args, limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT id, url_id, clicked_at, ip_hash, COALESCE(country_code, ''), COALESCE(city, ''),
		       COALESCE(user_agent, ''), COALESCE(browser, ''), COALESCE(os, ''), COALESCE(device_type, ''),
		       COALESCE(referer, ''), COALESCE(referer_domain, ''), COALESCE(request_id, '')
		FROM click_events
		WHERE %s
		ORDER BY clicked_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, len(args)+1, len(args)+2)

	rows, err := r.pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query click events: %w", err)
	}
	defer rows.Close()

	var events []domain.ClickEvent
	for rows.Next() {
		var e domain.ClickEvent
		err := rows.Scan(
			&e.ID,
			&e.URLID,
			&e.ClickedAt,
			&e.IPHash,
			&e.CountryCode,
			&e.City,
			&e.UserAgent,
			&e.Browser,
			&e.OS,
			&e.DeviceType,
			&e.Referer,
			&e.RefererDomain,
			&e.RequestID,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan click event row: %w", err)
		}
		events = append(events, e)
	}

	return events, totalCount, nil
}

// GetSummary compiles aggregated metrics (total, unique, top breakdowns, time series) for a URL.
func (r *PostgresAnalyticsRepo) GetSummary(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, interval string) (*domain.AnalyticsSummary, error) {
	if interval != "hour" {
		interval = "day"
	}

	now := time.Now().UTC()
	if endTime == nil {
		endTime = &now
	}
	if startTime == nil {
		defaultStart := now.AddDate(0, 0, -30) // Default 30 days
		startTime = &defaultStart
	}

	summary := &domain.AnalyticsSummary{
		URLID: urlID,
	}

	// 1. Total Clicks & Unique Visitors
	totalsQuery := `
		SELECT COUNT(*), COUNT(DISTINCT ip_hash)
		FROM click_events
		WHERE url_id = $1 AND clicked_at >= $2 AND clicked_at <= $3
	`
	err := r.pool.QueryRow(ctx, totalsQuery, urlID, *startTime, *endTime).Scan(
		&summary.TotalClicks,
		&summary.UniqueVisitors,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query total metrics: %w", err)
	}

	if summary.TotalClicks == 0 {
		return summary, nil
	}

	// 2. Top Referrers
	summary.TopReferrers, _ = r.fetchTopItems(ctx, urlID, *startTime, *endTime, "referer_domain", summary.TotalClicks)

	// 3. Top Countries
	summary.TopCountries, _ = r.fetchTopItems(ctx, urlID, *startTime, *endTime, "country_code", summary.TotalClicks)

	// 4. Top Devices
	summary.TopDevices, _ = r.fetchTopItems(ctx, urlID, *startTime, *endTime, "device_type", summary.TotalClicks)

	// 5. Top Browsers
	summary.TopBrowsers, _ = r.fetchTopItems(ctx, urlID, *startTime, *endTime, "browser", summary.TotalClicks)

	// 6. Top OS
	summary.TopOS, _ = r.fetchTopItems(ctx, urlID, *startTime, *endTime, "os", summary.TotalClicks)

	// 7. Time Series Bucketing
	var timeSeriesQuery string
	if interval == "hour" {
		timeSeriesQuery = `
			SELECT date_trunc('hour', clicked_at) AS bucket, COUNT(*)
			FROM click_events
			WHERE url_id = $1 AND clicked_at >= $2 AND clicked_at <= $3
			GROUP BY bucket
			ORDER BY bucket ASC
		`
	} else {
		timeSeriesQuery = `
			SELECT date_trunc('day', clicked_at) AS bucket, COUNT(*)
			FROM click_events
			WHERE url_id = $1 AND clicked_at >= $2 AND clicked_at <= $3
			GROUP BY bucket
			ORDER BY bucket ASC
		`
	}

	tsRows, err := r.pool.Query(ctx, timeSeriesQuery, urlID, *startTime, *endTime)
	if err == nil {
		defer tsRows.Close()
		for tsRows.Next() {
			var pt domain.TimeSeriesPoint
			if err := tsRows.Scan(&pt.Timestamp, &pt.Clicks); err == nil {
				summary.TimeSeries = append(summary.TimeSeries, pt)
			}
		}
	}

	return summary, nil
}

func (r *PostgresAnalyticsRepo) fetchTopItems(ctx context.Context, urlID uuid.UUID, startTime, endTime time.Time, column string, totalClicks int64) ([]domain.TopItem, error) {
	query := fmt.Sprintf(`
		SELECT COALESCE(%s, 'Unknown') AS val, COUNT(*)
		FROM click_events
		WHERE url_id = $1 AND clicked_at >= $2 AND clicked_at <= $3 AND %s IS NOT NULL AND %s != ''
		GROUP BY val
		ORDER BY COUNT(*) DESC
		LIMIT 10
	`, column, column, column)

	rows, err := r.pool.Query(ctx, query, urlID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.TopItem
	for rows.Next() {
		var item domain.TopItem
		if err := rows.Scan(&item.Name, &item.Count); err == nil {
			if totalClicks > 0 {
				item.Percentage = float64(item.Count) / float64(totalClicks) * 100
			}
			items = append(items, item)
		}
	}

	return items, nil
}
