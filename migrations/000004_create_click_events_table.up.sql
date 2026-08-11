-- Up Migration: 000004_create_click_events_table
CREATE TABLE IF NOT EXISTS click_events (
    id BIGSERIAL PRIMARY KEY,
    url_id UUID NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    clicked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_hash VARCHAR(64) NOT NULL,
    country_code VARCHAR(2),
    city VARCHAR(100),
    user_agent TEXT,
    browser VARCHAR(50),
    os VARCHAR(50),
    device_type VARCHAR(30),
    referer TEXT,
    referer_domain VARCHAR(255),
    request_id VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_click_events_url_time ON click_events(url_id, clicked_at DESC);
CREATE INDEX IF NOT EXISTS idx_click_events_url_ip ON click_events(url_id, ip_hash);
CREATE INDEX IF NOT EXISTS idx_click_events_time ON click_events(clicked_at);
