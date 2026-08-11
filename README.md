# 🔗 Link Shortener — Production-Grade URL Shortener Backend

A high-performance, production-ready URL shortener backend built with **Go**, **Gin**, **PostgreSQL (Supabase)**, and **Redis**. Engineered for high scalability, security, and sub-millisecond redirect latency.

[![Go Version](https://img.shields.io/badge/go-1.24+-00ADD8?logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green)](#license)
[![Architecture](https://img.shields.io/badge/architecture-Clean%20%2B%20Feature--Driven-blue)](#architecture)

---

## ✨ Features

| Feature | Details |
|---|---|
| 🔐 **Authentication** | JWT access tokens (15m) + refresh token rotation (7d), bcrypt cost 12 |
| 🔑 **API Keys** | `ls_live_` prefixed, SHA-256 hashed, one-time display, per-key rate limits |
| 🔗 **URL Shortening** | Base62 short codes, custom aliases, expiration dates, enable/disable |
| ⚡ **High-Speed Redirect** | Redis cache-aside, ~375 ns on cache hit, 0 heap allocations |
| 📊 **Click Analytics** | Async batch ingestion, UA parsing, IP anonymization, time-series data |
| 🛡️ **Rate Limiting** | Distributed Redis sliding-window (Lua), per-tier configurable limits |
| 🔒 **SSRF Protection** | RFC1918, loopback, cloud metadata IP blocking at validation layer |
| 🩺 **Health Probes** | `/health` (liveness) and `/ready` (readiness, checks PG + Redis) |
| 📝 **Structured Logging** | zerolog with request IDs, zero sensitive data leakage |
| 🐳 **Docker** | Multi-stage Alpine image, non-root user, graceful shutdown |

---

## 🏗️ Architecture

The project follows **Clean Architecture** combined with **Feature-Driven Architecture**. Code is organized around business capabilities, not technical layers.

```
internal/
├── config/                    # Environment-based configuration
├── features/
│   ├── auth/                  # Registration, login, token rotation
│   ├── users/                 # Profile management
│   ├── urls/                  # URL CRUD, alias validation, short code generation
│   ├── redirects/             # Hot-path redirect resolution (cache-aside)
│   ├── analytics/             # Async click ingestion, aggregation queries
│   ├── apikeys/               # API key lifecycle management
│   └── health/                # Liveness and readiness probes
├── shared/
│   ├── auth/                  # JWT service
│   ├── crypto/                # bcrypt, SHA-256 token hashing
│   ├── domain/                # AppError, shared value objects (URL validation)
│   ├── infrastructure/
│   │   ├── database/          # pgxpool connection, transaction helpers
│   │   ├── redis/             # go-redis/v9 client wrapper
│   │   └── logger/            # zerolog structured logger
│   └── middleware/            # Auth, CORS, Rate limiting, Security headers
└── server/                    # HTTP server bootstrap, dependency wiring, graceful shutdown
```

**Dependency Direction**: `Domain` → `UseCase` → `Infrastructure/Delivery`
No framework packages (`gin`, `pgx`, `redis`) leak into domain models.

---

## 🚀 Quick Start

### Prerequisites

- Go 1.24+
- Docker and Docker Compose
- PostgreSQL 16+ (or Supabase project)
- Redis 7+

### 1. Clone and configure

```bash
git clone https://github.com/your-org/link-shortener.git
cd link-shortener
cp .env.example .env
# Edit .env — at minimum set DB_PASSWORD and a secure JWT_SECRET
```

### 2. Start local stack (Docker)

```bash
# Starts app + PostgreSQL + Redis
make docker-up
```

### 3. Run migrations

```bash
make migrate-up
```

### 4. Run locally (without Docker)

```bash
# Ensure PostgreSQL and Redis are running
make run
```

---

## ⚙️ Configuration

All configuration is read from environment variables. See `.env.example` for the full reference.

### Key Variables

| Variable | Default | Description |
|---|---|---|
| `APP_ENV` | `development` | `development`, `staging`, or `production` |
| `APP_BASE_URL` | `http://localhost:8080` | Public base URL for generated short links |
| `JWT_SECRET` | *(insecure default)* | **Must be 32+ chars in production** |
| `JWT_ACCESS_EXPIRATION` | `15m` | Access token lifetime |
| `JWT_REFRESH_EXPIRATION` | `168h` | Refresh token lifetime (7 days) |
| `DATABASE_URL` | *(empty)* | Full DSN — takes precedence over individual `DB_*` vars |
| `DB_MAX_CONNS` | `25` | Max PostgreSQL pool connections per pod |
| `REDIS_URL` | *(empty)* | Full Redis URL — takes precedence over `REDIS_*` vars |
| `RATE_LIMIT_ENABLED` | `true` | Toggle distributed rate limiting |
| `RATE_LIMIT_PUBLIC_REDIRECT_RPM` | `600` | Redirect abuse limit (per IP) |
| `LOG_FORMAT` | `json` | `json` (production) or `console` (development) |

> **Production Note**: Set `APP_ENV=production`. The server refuses to start if `JWT_SECRET` is the default development value.

---

## 🗄️ Database Schema

```
users              — UUID PK, email (unique), bcrypt hash, display_name, role, is_active
refresh_tokens     — token_hash (SHA-256), user_id FK, device_info, ip_address, expires_at
urls               — UUID PK, user_id FK, short_code (unique), original_url, is_active, expires_at, clicks_count
click_events       — BIGSERIAL PK, url_id FK, clicked_at, ip_hash, browser, os, device_type, referer_domain
api_keys           — UUID PK, user_id FK, key_prefix, key_hash (unique), is_active, expires_at, last_used_at
```

### Migrations

```bash
make migrate-up      # Apply all pending migrations
make migrate-down    # Rollback last migration
make migrate-status  # Show migration status
```

---

## 📡 API Reference

Base URL: `http://localhost:8080`
Full OpenAPI 3.0 spec: `docs/swagger/openapi.yaml`

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Register new account, returns JWT + refresh token |
| `POST` | `/api/v1/auth/login` | Login, returns JWT + refresh token |
| `POST` | `/api/v1/auth/refresh` | Rotate refresh token, new access + refresh token |
| `POST` | `/api/v1/auth/logout` | Revoke refresh token |

### User Profile

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/users/me` | Get current user profile |
| `PATCH` | `/api/v1/users/me` | Update display name |

### URL Management

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/urls` | Create short URL (custom alias, expiry, title) |
| `GET` | `/api/v1/urls` | List user's URLs (paginated, searchable) |
| `GET` | `/api/v1/urls/:id` | Get URL detail |
| `PATCH` | `/api/v1/urls/:id` | Update URL (original URL, alias, active state) |
| `DELETE` | `/api/v1/urls/:id` | Soft-delete URL |

### Analytics

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/urls/:id/analytics` | List raw click events (paginated) |
| `GET` | `/api/v1/urls/:id/analytics/summary` | Aggregated summary with time-series |

### API Keys

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/api-keys` | Create API key (raw key shown **once only**) |
| `GET` | `/api/v1/api-keys` | List API keys (masked prefix only) |
| `DELETE` | `/api/v1/api-keys/:id` | Revoke API key |

### Redirect (Public Hot-Path)

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/:short_code` | Resolve and redirect — `307 Temporary Redirect` |

### System

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Liveness probe (always 200 if alive) |
| `GET` | `/ready` | Readiness probe (checks PG + Redis) |
| `GET` | `/api/v1/ping` | API ping |

---

## 🔒 Authentication Methods

Two authentication methods are supported simultaneously:

**1. JWT Bearer Token** (for browser or session clients)
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**2. API Key** (for programmatic or machine clients)
```http
X-API-Key: ls_live_a1b2c3d4e5f6...
```

---

## 🚦 Rate Limiting

All limits are distributed across pods via atomic Redis Lua sliding-window scripts.

| Route Group | Limit | Scope |
|---|---|---|
| Auth endpoints | 10 RPM | Per IP |
| URL management | 60 RPM | Per authenticated client |
| Analytics APIs | 120 RPM | Per authenticated client |
| API key management | 30 RPM | Per authenticated client |
| Redirect hot-path | 1,000 RPM | Per IP |

**HTTP 429 Response Headers:**
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1723356000
Retry-After: 42
```

---

## ⚡ Performance

Benchmarked on Intel Core i9-13900H (amd64):

| Flow | Latency | Memory | Allocs |
|---|---|---|---|
| Redirect — Redis cache hit | **375 ns/op** | **0 B/op** | **0 allocs** |
| Redirect — cache miss (DB fallback) | 788 ns/op | 192 B/op | 3 allocs |
| URL creation | 649 ns/op | 352 B/op | 4 allocs |
| API Key validation | 238 ns/op | 96 B/op | 3 allocs |
| JWT validation | 3,189 ns/op | 2,848 B/op | 31 allocs |
| Rate limit key extraction | 118 ns/op | 37 B/op | 1 alloc |

---

## 🐳 Docker

```bash
# Build and start full stack
make docker-up

# Stop stack
make docker-down

# Build image only
docker build -f deployments/Dockerfile -t link-shortener:latest .
```

The production image uses:
- **Multi-stage build**: `golang:1.24-alpine` builder → `alpine:3.21` runtime
- **Non-root user**: `appuser` (UID 10001)
- **Stripped binary**: `-ldflags="-s -w" -trimpath`
- Approximately **25 MB** final image size

---

## 🧪 Testing

```bash
# Run all tests
make test

# Run with race detection (recommended)
make test-race

# Run benchmarks
go test -bench="." -benchmem -run="^$" ./...
```

---

## 📁 Project Structure

```
link-shortener/
├── cmd/
│   ├── server/          # Application entrypoint
│   └── migrate/         # Database migration CLI
├── deployments/
│   ├── Dockerfile       # Multi-stage production image
│   └── docker-compose.yml
├── docs/
│   └── swagger/
│       └── openapi.yaml # OpenAPI 3.0 specification
├── internal/            # All application code (see Architecture section)
├── migrations/          # Sequential SQL migrations (up + down)
├── .env.example         # Configuration reference
├── Makefile             # Development shortcuts
└── go.mod
```

---

## 🛠️ Makefile Reference

```bash
make run            # Run server locally
make test           # Run test suite
make test-race      # Run tests with race detector
make build          # Build server and migrate binaries
make migrate-up     # Apply pending migrations
make migrate-down   # Rollback last migration
make migrate-status # Show migration state
make docker-up      # Start Docker Compose stack
make docker-down    # Stop Docker Compose stack
```

---

## 📄 License

MIT License — see LICENSE for details.
