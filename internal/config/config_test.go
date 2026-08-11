package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load_Defaults(t *testing.T) {
	// Clear any overriding env variables
	os.Clearenv()

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Check app defaults
	assert.Equal(t, EnvDevelopment, cfg.App.Environment)
	assert.Equal(t, "link-shortener", cfg.App.Name)
	assert.Equal(t, "http://localhost:8080", cfg.App.BaseURL)

	// Check HTTP defaults
	assert.Equal(t, 8080, cfg.HTTP.Port)
	assert.Equal(t, "0.0.0.0", cfg.HTTP.Host)
	assert.Equal(t, 10*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, int64(1024*1024), cfg.HTTP.MaxBodyBytes)

	// Check Postgres defaults
	assert.Equal(t, "localhost", cfg.Postgres.Host)
	assert.Equal(t, 5432, cfg.Postgres.Port)
	assert.Equal(t, "link_shortener", cfg.Postgres.Database)
	assert.Equal(t, int32(25), cfg.Postgres.MaxConns)

	// Check Redis defaults
	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 6379, cfg.Redis.Port)
	assert.Equal(t, 50, cfg.Redis.PoolSize)

	// Check DSN calculation
	expectedDSN := "postgres://postgres:postgres@localhost:5432/link_shortener?sslmode=disable"
	assert.Equal(t, expectedDSN, cfg.Postgres.ConnectionString())
}

func TestConfig_Load_CustomEnv(t *testing.T) {
	os.Clearenv()
	t.Setenv("APP_ENV", "staging")
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://custom_user:custom_pass@supabase.io:6543/custom_db?sslmode=require")
	t.Setenv("REDIS_HOST", "redis.internal")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("JWT_SECRET", "custom-long-secret-for-staging-12345678")
	t.Setenv("RATE_LIMIT_PUBLIC_REDIRECT_RPM", "1200")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://example.com,https://app.example.com")

	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, EnvStaging, cfg.App.Environment)
	assert.Equal(t, 9090, cfg.HTTP.Port)
	assert.Equal(t, "postgres://custom_user:custom_pass@supabase.io:6543/custom_db?sslmode=require", cfg.Postgres.ConnectionString())
	assert.Equal(t, "redis.internal", cfg.Redis.Host)
	assert.Equal(t, 6380, cfg.Redis.Port)
	assert.Equal(t, "custom-long-secret-for-staging-12345678", cfg.JWT.Secret)
	assert.Equal(t, 1200, cfg.RateLimit.PublicRedirectRPM)
	assert.Equal(t, []string{"https://example.com", "https://app.example.com"}, cfg.CORS.AllowedOrigins)
}

func TestConfig_Validation_Errors(t *testing.T) {
	t.Run("Invalid HTTP port", func(t *testing.T) {
		cfg := &Config{
			HTTP: HTTPConfig{Port: 70000},
		}
		assert.Error(t, cfg.Validate())
	})

	t.Run("Production requires secure JWT_SECRET", func(t *testing.T) {
		cfg := &Config{
			App:  AppConfig{Environment: EnvProduction},
			HTTP: HTTPConfig{Port: 8080},
			JWT:  JWTConfig{Secret: "short"},
			Postgres: PostgresConfig{
				MaxConns: 25,
				MinConns: 5,
			},
			RateLimit: RateLimitConfig{
				PublicRedirectRPM: 600,
				PublicAPIRPM:      20,
			},
		}
		err := cfg.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "JWT_SECRET must be at least 32 characters long in production")
	})

	t.Run("Invalid Postgres pool configuration", func(t *testing.T) {
		cfg := &Config{
			App:  AppConfig{Environment: EnvDevelopment},
			HTTP: HTTPConfig{Port: 8080},
			Postgres: PostgresConfig{
				MaxConns: 5,
				MinConns: 10, // MinConns > MaxConns is invalid
			},
			RateLimit: RateLimitConfig{
				PublicRedirectRPM: 600,
				PublicAPIRPM:      20,
			},
		}
		err := cfg.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "DB_MIN_CONNS must be >= 0 and <= DB_MAX_CONNS")
	})
}
