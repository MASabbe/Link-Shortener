package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

// Sliding window rate limiter Lua script
const slidingWindowLuaScript = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local clearBefore = now - window

-- Remove old request timestamps outside the window
redis.call('ZREMRANGEBYSCORE', key, 0, clearBefore)

-- Get current request count in the window
local currentRequests = redis.call('ZCARD', key)

if currentRequests < limit then
    -- Record current request
    redis.call('ZADD', key, now, now .. '-' .. ARGV[4])
    redis.call('EXPIRE', key, window + 1)
    return {1, limit - currentRequests - 1, window}
else
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    local retryAfter = 1
    if #oldest > 1 then
        retryAfter = math.max(1, math.ceil((tonumber(oldest[2]) + window) - now))
    end
    return {0, 0, retryAfter}
end
`

// KeyExtractor extracts a unique rate limiting key from the HTTP context.
type KeyExtractor func(c *gin.Context) string

// KeyByClient extracts the client identity (API key ID > User ID > Client IP).
func KeyByClient(c *gin.Context) string {
	if apiKeyID := GetAPIKeyID(c); apiKeyID != nil {
		return "apikey:" + apiKeyID.String()
	}
	if userID, err := GetAuthUserID(c); err == nil {
		return "user:" + userID.String()
	}
	return "ip:" + c.ClientIP()
}

// KeyByIP extracts only the client IP address (useful for public/unauthenticated endpoints).
func KeyByIP(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

// RateLimit creates a distributed Redis-backed rate limiting middleware.
func RateLimit(rdb *redis.Client, prefix string, limit int, window time.Duration, keyFunc KeyExtractor, log *logger.Logger) gin.HandlerFunc {
	if log == nil {
		log = logger.NewNop()
	}
	if keyFunc == nil {
		keyFunc = KeyByClient
	}
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = 1 * time.Minute
	}

	windowSecs := int(window.Seconds())
	luaScript := redis.NewScript(slidingWindowLuaScript)

	return func(c *gin.Context) {
		if rdb == nil {
			c.Next() // Redis not configured, fail open
			return
		}

		clientKey := keyFunc(c)
		redisKey := fmt.Sprintf("ratelimit:%s:%s", prefix, clientKey)
		nowUnix := time.Now().UTC().Unix()

		// Generate random nonce to avoid member collision in sorted set
		nonceBytes := make([]byte, 4)
		_, _ = rand.Read(nonceBytes)
		nonce := hex.EncodeToString(nonceBytes)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 500*time.Millisecond)
		defer cancel()

		res, err := luaScript.Run(ctx, rdb, []string{redisKey}, nowUnix, windowSecs, limit, nonce).Slice()
		if err != nil {
			// Redis failure resilience: fail OPEN so service stays available
			log.Warn("Rate limiter Redis failure, failing open", map[string]interface{}{
				"error":     err.Error(),
				"redis_key": redisKey,
			})
			c.Next()
			return
		}

		if len(res) < 3 {
			c.Next()
			return
		}

		allowed, _ := res[0].(int64)
		remaining, _ := res[1].(int64)
		resetOrRetry, _ := res[2].(int64)

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(resetOrRetry, 10))

		if allowed == 0 {
			c.Header("Retry-After", strconv.FormatInt(resetOrRetry, 10))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, ErrorEnvelope{
				Success: false,
				Error: ErrorDetail{
					Code:    domain.CodeRateLimitExceeded,
					Message: fmt.Sprintf("Rate limit exceeded. Try again in %d seconds", resetOrRetry),
				},
				RequestID: GetRequestID(c),
			})
			return
		}

		c.Next()
	}
}
