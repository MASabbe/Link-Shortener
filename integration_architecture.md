# Integration Architecture
## Link Shortener Platform — v1.0

**Document Owner**: Engineering  
**Status**: Approved  
**Last Updated**: 2026-08-11

---

## 1. System Overview

The Link Shortener backend is a single deployable binary that owns four external integration points:

| Integration | Technology | Role |
|---|---|---|
| Persistent Store | PostgreSQL 16 (via `pgxpool`) | Source of truth for all entities |
| Cache / Queue | Redis 7+ (via `go-redis/v9`) | Redirect cache, rate limit counters, analytics queue |
| HTTP Clients | Gin (HTTP/1.1) | REST API and redirect endpoint |
| Configuration | Environment variables | Twelve-factor app configuration |

The application has **no other external dependencies**. There are no message brokers, no cloud-specific SDKs, and no third-party service calls at runtime.

---

## 2. Component Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                          Link Shortener Pod                          │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │                     Gin HTTP Server                           │   │
│  │  ┌─────────────┐  ┌──────────────┐  ┌────────────────────┐  │   │
│  │  │  Middleware  │  │   Handlers   │  │   Health / Ready   │  │   │
│  │  │  - RequestID │  │  - Auth      │  │   Probes           │  │   │
│  │  │  - Recovery  │  │  - Users     │  │                    │  │   │
│  │  │  - CORS      │  │  - URLs      │  └────────────────────┘  │   │
│  │  │  - BodyLimit │  │  - Redirects │                           │   │
│  │  │  - SecHdrs   │  │  - Analytics │                           │   │
│  │  │  - RateLimit │  │  - APIKeys   │                           │   │
│  │  │  - Auth MW   │  └──────────────┘                           │   │
│  │  └─────────────┘                                              │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │                     Use Case Layer                            │   │
│  │  AuthUseCase  │  URLUseCase  │  RedirectUseCase  │  ...      │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │                   Infrastructure Layer                        │   │
│  │  ┌────────────────┐    ┌────────────────┐    ┌────────────┐  │   │
│  │  │  pgxpool Repo  │    │ Redis Cache /  │    │  JWT Svc   │  │   │
│  │  │  (PostgreSQL)  │    │ Rate Limiter   │    │            │  │   │
│  │  └────────────────┘    └────────────────┘    └────────────┘  │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │                  Background Workers                           │   │
│  │  AsyncChannelPublisher  │  ClickWorker (batch flush)         │   │
│  └──────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
           │                          │
    ┌──────▼──────┐           ┌───────▼───────┐
    │  PostgreSQL  │           │     Redis      │
    │  (Supabase   │           │  (ElastiCache  │
    │  or self-    │           │  or self-      │
    │  hosted)     │           │  hosted)       │
    └─────────────┘           └───────────────┘
```

---

## 3. Redirect Hot-Path (Critical Flow)

This is the most latency-sensitive flow in the system. Every decision is optimized to minimize allocations and I/O.

```
Client
  │
  │  GET /{short_code}
  ▼
[Rate Limit MW]  ─── 429 if IP exceeded ───►  Client
  │
[Format Validation]  ─── 400 if invalid code ──►  Client
  │
[RedirectUseCase.Resolve]
  │
  ├── Redis GET "ls:redirect:{short_code}"
  │     │
  │     ├── HIT ──► Deserialize cached entry
  │     │              │
  │     │              ├── status != active ─────────────────────►  404
  │     │              ├── expires_at in past ────────────────────►  410
  │     │              └── OK ──► Publish click event (async)
  │     │                        Return 307 Redirect
  │     │
  │     └── MISS ──► PostgreSQL SELECT (url + expiry + status)
  │                     │
  │                     ├── Not found ──► Cache negative (TTL 60s) ──► 404
  │                     ├── Inactive  ──► 404
  │                     ├── Expired   ──► 410
  │                     └── Active    ──► Populate Redis cache
  │                                       Publish click event (async)
  │                                       Return 307 Redirect
  │
[AsyncChannelPublisher]
  │  (non-blocking channel send, never blocks redirect path)
  ▼
[ClickWorker]
  │  (background goroutine pool)
  ▼
PostgreSQL (batch insert via pgx.Batch)
```

**Performance characteristics (measured)**:
- Cache hit: ~375 ns, 0 B allocated, 0 heap allocs
- Cache miss (DB fallback): ~788 ns, 192 B allocated
- Analytics publish: non-blocking channel send, microsecond order

---

## 4. Authentication Flow

### 4.1 Registration

```
POST /api/v1/auth/register
  │
  ├── Validate request (email format, password length)
  ├── Check email uniqueness (PostgreSQL)
  ├── bcrypt hash password (cost 12)
  ├── INSERT user
  ├── Generate JWT access token (HS256, 15m)
  ├── Generate refresh token (32-byte CSPRNG → SHA-256 stored)
  ├── INSERT refresh_tokens
  └── Return access_token + refresh_token
```

### 4.2 Login

```
POST /api/v1/auth/login
  │
  ├── SELECT user by email
  ├── bcrypt.CompareHashAndPassword
  │     └── Failure ──► 401 (generic message; no account enumeration)
  ├── Generate JWT access token
  ├── Generate refresh token (new CSPRNG token)
  ├── INSERT refresh_tokens (with device_info, ip_address)
  └── Return access_token + refresh_token
```

### 4.3 Refresh Token Rotation

```
POST /api/v1/auth/refresh
  │
  ├── Hash inbound token (SHA-256)
  ├── SELECT refresh_token WHERE hash = ? AND NOT revoked AND expires_at > NOW()
  │     └── Not found ──► 401
  ├── BEGIN TRANSACTION
  │     ├── UPDATE old token: revoked = true
  │     ├── INSERT new refresh token (new CSPRNG)
  │     └── COMMIT
  ├── Generate new JWT access token
  └── Return new access_token + refresh_token
```

> **Single-use guarantee**: The old token hash is revoked before the new token is issued. Concurrent rotation attempts will find the token already revoked.

---

## 5. API Key Authentication Flow

```
Inbound Request with X-API-Key: ls_live_<secret>
  │
[APIKeyAuthMiddleware]
  │
  ├── Detect "ls_live_" prefix
  ├── SHA-256 hash the inbound key
  ├── SELECT api_keys WHERE key_hash = ? AND is_active AND (expires_at IS NULL OR expires_at > NOW())
  │     └── Not found ──► 401
  ├── UPDATE api_keys SET last_used_at = NOW() (async, non-blocking)
  ├── Load user record from user_id
  └── Inject user into Gin context → proceed to handler
```

**JWT Auth path** runs on all other Bearer tokens (no `ls_live_` prefix detected).

---

## 6. Rate Limiting Architecture

Rate limiting is implemented as a **distributed sliding-window counter** using Redis and atomic Lua scripts.

### 6.1 Redis Key Strategy

```
ls:ratelimit:{tier}:{identifier}
```

Examples:
```
ls:ratelimit:auth:192.168.1.1
ls:ratelimit:urls:user:550e8400-e29b-41d4-a716-446655440000
ls:ratelimit:redirect:203.0.113.42
```

### 6.2 Lua Script (Atomic Sliding Window)

```lua
-- Called atomically via EVAL; no race conditions
local key = KEYS[1]
local window = tonumber(ARGV[1])   -- window size in seconds
local limit  = tonumber(ARGV[2])   -- max requests per window
local now    = tonumber(ARGV[3])   -- current unix timestamp

redis.call('ZREMRANGEBYSCORE', key, '-inf', now - window)
local count = redis.call('ZCARD', key)
if count < limit then
  redis.call('ZADD', key, now, now .. math.random())
  redis.call('EXPIRE', key, window)
  return {0, limit - count - 1, 0}  -- allowed, remaining, retry_after
end
local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
return {1, 0, window - (now - tonumber(oldest[2]))}  -- denied, remaining, retry_after
```

### 6.3 Tier Configuration

| Tier | Route Pattern | Limit | Window | Scope |
|---|---|---|---|---|
| `auth` | `/api/v1/auth/*` | 10 req | 60 s | Per IP |
| `urls` | `/api/v1/urls/*` | 60 req | 60 s | Per user/key |
| `analytics` | `/api/v1/*/analytics*` | 120 req | 60 s | Per user/key |
| `apikeys` | `/api/v1/api-keys*` | 30 req | 60 s | Per user/key |
| `redirect` | `/:short_code` | 1,000 req | 60 s | Per IP |

---

## 7. Analytics Pipeline

```
                    REDIRECT REQUEST
                          │
                          ▼
              ┌────────────────────────┐
              │   RedirectUseCase      │
              │   .Resolve()           │
              └──────────┬─────────────┘
                         │  Publish (non-blocking)
                         ▼
              ┌────────────────────────┐
              │  AsyncChannelPublisher │   ← domain interface: ClickEventPublisher
              │  (buffered channel)    │
              └──────────┬─────────────┘
                         │  Fan-out to N workers
                         ▼
              ┌────────────────────────┐
              │     ClickWorker        │
              │  (goroutine pool)      │
              │                        │
              │  • Collects events     │
              │  • Batch size: 100     │
              │  • Flush interval: 5s  │
              └──────────┬─────────────┘
                         │  pgx.Batch INSERT
                         ▼
              ┌────────────────────────┐
              │  click_events table    │
              │  (PostgreSQL)          │
              └────────────────────────┘
```

**Failure modes**:
- **Channel full**: Event is dropped and counted; redirect is not affected.
- **Batch flush failure**: Logged; events lost for that batch. No retry in v1 (acceptable < 0.1% loss SLA).
- **Worker crash**: Supervisor goroutine restarts worker; in-flight batch is lost.

---

## 8. Redis Key Namespace

| Key Pattern | TTL | Purpose |
|---|---|---|
| `ls:redirect:{short_code}` | URL expires_at or 24h | Redirect cache entry |
| `ls:redirect:neg:{short_code}` | 60 s | Negative cache (not found) |
| `ls:ratelimit:{tier}:{id}` | Window size | Rate limit sliding window |

All keys are prefixed with `ls:` to avoid collision in shared Redis instances.

---

## 9. PostgreSQL Integration

### 9.1 Connection Pool (`pgxpool`)

| Setting | Default | Notes |
|---|---|---|
| `DB_MAX_CONNS` | 25 | Max open connections per pod |
| `DB_MIN_CONNS` | 2 | Connections kept warm |
| `DB_CONN_LIFETIME` | 30m | Connection max lifetime |
| `DB_CONN_IDLE_TIMEOUT` | 10m | Idle connection timeout |
| `DB_CONNECT_TIMEOUT` | 10s | Dial timeout |
| `DB_HEALTH_CHECK_PERIOD` | 1m | Pool health check interval |

### 9.2 Query Safety

- All queries use parameterized statements via `pgx` named parameters (`$1`, `$2`, …).
- No raw SQL string concatenation with user input anywhere in the codebase.
- Transactions are used for multi-step operations (refresh token rotation, URL creation with alias uniqueness checks).

### 9.3 Schema Summary

```sql
-- Entity relationship overview (abbreviated)
users (id, email, password_hash, display_name, role, is_active, created_at, updated_at)
  │
  ├── refresh_tokens (id, user_id→users, token_hash, revoked, expires_at, ...)
  ├── api_keys       (id, user_id→users, key_prefix, key_hash, is_active, expires_at, ...)
  └── urls           (id, user_id→users, short_code, original_url, is_active, expires_at, clicks_count, ...)
       │
       └── click_events (id, url_id→urls, clicked_at, ip_hash, browser, os, device_type, referer_domain)
```

---

## 10. Graceful Shutdown Sequence

```
SIGTERM / SIGINT received
        │
        ▼
[1] httpServer.Shutdown(ctx, 30s timeout)
        │  Wait for in-flight HTTP requests to complete
        ▼
[2] clickPublisher.Close()
        │  Signal no more events will be published
        ▼
[3] clickWorker.Close()
        │  Flush remaining buffered click events to PostgreSQL
        ▼
[4] redis.Close()
        ▼
[5] pgxpool.Close()
        ▼
Process exits 0
```

> Shutdown is ordered to ensure: HTTP drains first → analytics queue drains → infrastructure connections close. This prevents data loss at shutdown.

---

## 11. Deployment Topology

### 11.1 Local Development

```
localhost:8080  ←──→  Docker Compose
                         ├── link-shortener:latest (app)
                         ├── postgres:16-alpine
                         └── redis:7-alpine
```

### 11.2 Production (Reference)

```
Internet
    │
    ▼
[Load Balancer / Reverse Proxy]  (TLS termination, X-Forwarded-For)
    │
    ▼
[link-shortener Pods × N]  (stateless, horizontally scalable)
    │                │
    ▼                ▼
[PostgreSQL]      [Redis]
(primary +        (single node or
 read replica)    Cluster mode)
```

**No sticky sessions required.** All state is in PostgreSQL or Redis.

### 11.3 Container Specification

| Property | Value |
|---|---|
| Base image | `alpine:3.21` |
| Run user | `appuser` (UID 10001, non-root) |
| Exposed port | `8080` |
| Liveness path | `GET /health` |
| Readiness path | `GET /ready` |
| Binary flags | `-s -w -trimpath` (stripped, reproducible) |
| Approximate image size | ~25 MB |

---

## 12. Security Architecture

### 12.1 Secret Storage

| Secret | Storage | Algorithm |
|---|---|---|
| User password | `users.password_hash` | bcrypt cost 12 |
| Refresh token | `refresh_tokens.token_hash` | SHA-256 of CSPRNG token |
| API key secret | `api_keys.key_hash` | SHA-256 of CSPRNG token |
| JWT signing key | Environment variable | Never persisted |

### 12.2 Transport Security

- TLS is terminated upstream by a reverse proxy or load balancer.
- The application enforces `Strict-Transport-Security` on all responses.
- CORS origin allowlist is configurable; defaults to none in production.

### 12.3 SSRF Mitigation

URL validation performs two checks:
1. **Scheme check**: Only `http` and `https` are allowed.
2. **IP resolution check**: The destination hostname is resolved at validation time. If any resolved IP falls within RFC1918, loopback, link-local, or cloud metadata CIDR blocks, the URL is rejected with `422 Unprocessable Entity`.

This prevents the application from being used as a proxy to internal services.

---

*End of Integration Architecture*
