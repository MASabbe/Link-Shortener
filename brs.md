# Business Requirements Specification (BRS)
## Link Shortener Platform — v1.0

**Document Owner**: Engineering  
**Status**: Approved  
**Last Updated**: 2026-08-11

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Business Context](#2-business-context)
3. [Stakeholders](#3-stakeholders)
4. [Product Scope](#4-product-scope)
5. [Functional Requirements](#5-functional-requirements)
6. [Non-Functional Requirements](#6-non-functional-requirements)
7. [Security Requirements](#7-security-requirements)
8. [Data Requirements](#8-data-requirements)
9. [Integration Requirements](#9-integration-requirements)
10. [Constraints and Assumptions](#10-constraints-and-assumptions)
11. [Acceptance Criteria](#11-acceptance-criteria)
12. [Open Items](#12-open-items)

---

## 1. Executive Summary

Link Shortener is a production-grade URL shortening platform that enables authenticated users and machine clients to create, manage, and track short links at scale. The system is designed to serve high-volume redirect traffic with minimal latency while providing rich analytics and a programmable API.

The primary business driver is **sub-millisecond redirect performance** combined with **enterprise-grade security and programmability** (JWT sessions + API key authentication).

---

## 2. Business Context

### 2.1 Problem Statement

Organizations sharing URLs across marketing, product, and development workflows face three recurring problems:

1. **Long, untrustworthy URLs** reduce click-through rates in communications.
2. **No visibility** into how links are performing (clicks, geography, device split).
3. **No programmatic control** — link creation and management requires a manual UI.

### 2.2 Solution

A self-hosted URL shortener backend that:
- Is deployable anywhere (container, VM, Kubernetes, Supabase-backed).
- Exposes a clean REST API consumable by both humans (JWT) and machines (API keys).
- Delivers analytics without degrading redirect performance.

### 2.3 Success Metrics

| Metric | Target |
|---|---|
| P50 redirect latency (cache hit) | < 1 ms at application layer |
| P99 redirect latency (cache hit) | < 5 ms end-to-end |
| URL creation success rate | > 99.9% |
| Analytics data loss | < 0.1% of click events |
| Availability | > 99.5% monthly uptime |

---

## 3. Stakeholders

| Role | Responsibility |
|---|---|
| **Product Owner** | Define feature priorities and acceptance criteria |
| **Backend Engineering** | Design, implement, and operate the service |
| **Security Engineering** | Review auth, secret management, SSRF posture |
| **DevOps / SRE** | Deployment pipeline, infrastructure, monitoring |
| **API Consumer (Developer)** | Integrates via REST API and API keys |
| **End User (Browser)** | Creates links, views analytics via a future frontend |

---

## 4. Product Scope

### 4.1 In Scope — v1.0

- User registration and session management (JWT + refresh token rotation)
- URL creation, management (CRUD), and soft deletion
- Custom alias support for short codes
- Programmatic access via API keys
- Distributed, per-client rate limiting
- Asynchronous click analytics with aggregated reporting
- High-performance HTTP redirect endpoint
- Health and readiness probes for orchestration integration
- OpenAPI 3.0 specification
- Docker-based deployment

### 4.2 Out of Scope — v1.0

- Frontend / dashboard UI
- Link preview pages / splash pages
- QR code generation
- Team or organization accounts
- Geo-targeted redirects
- UTM parameter injection
- External analytics integrations (Google Analytics, Segment)
- Webhook notifications on click events
- Mobile SDKs

---

## 5. Functional Requirements

### 5.1 User Management

| ID | Requirement | Priority |
|---|---|---|
| UR-01 | Users can register with email and password | MUST |
| UR-02 | Passwords must be hashed using bcrypt (cost ≥ 12); plaintext must never be stored | MUST |
| UR-03 | Users can authenticate and receive a short-lived JWT access token (15m default) | MUST |
| UR-04 | Users receive a long-lived refresh token (7d default) upon login and registration | MUST |
| UR-05 | Refresh tokens must rotate on use (single-use); the old token is immediately invalidated | MUST |
| UR-06 | Users can log out, which revokes the active refresh token server-side | MUST |
| UR-07 | Users can retrieve and update their own profile (display name) | SHOULD |
| UR-08 | Each user has a role (`user`, `admin`) reserved for future authorization expansion | SHOULD |

### 5.2 URL Management

| ID | Requirement | Priority |
|---|---|---|
| URL-01 | Authenticated users can create a short URL from any valid HTTPS/HTTP URL | MUST |
| URL-02 | The system auto-generates a collision-resistant Base62 short code (6–8 chars default) | MUST |
| URL-03 | Users can provide a custom alias (3–50 chars, alphanumeric + hyphen) | SHOULD |
| URL-04 | Short codes are globally unique; the database enforces a unique constraint | MUST |
| URL-05 | URLs can have an optional expiration timestamp; expired URLs return 410 Gone | MUST |
| URL-06 | Users can enable or disable a URL; disabled URLs return 404 Not Found | MUST |
| URL-07 | Users can update the destination URL, alias, title, and expiration of their own URLs | MUST |
| URL-08 | Deleting a URL is a soft delete; the record is retained for analytics integrity | MUST |
| URL-09 | Users can list their own URLs with pagination and search | SHOULD |
| URL-10 | Reserved system aliases (e.g., `health`, `ready`, `api`) must be blocked from user creation | MUST |

### 5.3 Redirect

| ID | Requirement | Priority |
|---|---|---|
| RD-01 | `GET /{short_code}` resolves the short code and issues a `307 Temporary Redirect` | MUST |
| RD-02 | Resolution uses Redis as a primary cache (cache-aside pattern) | MUST |
| RD-03 | On cache miss, the system falls back to PostgreSQL and populates the cache | MUST |
| RD-04 | Expired URLs must not redirect; return 410 Gone | MUST |
| RD-05 | Disabled or deleted URLs must not redirect; return 404 Not Found | MUST |
| RD-06 | A click event is published asynchronously; redirect performance is not degraded | MUST |
| RD-07 | Non-existent short codes are negatively cached to prevent database hammering | SHOULD |
| RD-08 | Redis unavailability falls back gracefully to PostgreSQL without crashing | MUST |

### 5.4 Click Analytics

| ID | Requirement | Priority |
|---|---|---|
| AN-01 | Each redirect triggers a click event (URL ID, timestamp, IP hash, user agent, referrer) | MUST |
| AN-02 | Click events must be published to a background worker; not written synchronously to PostgreSQL | MUST |
| AN-03 | The background worker persists events in configurable batches for efficiency | MUST |
| AN-04 | Authenticated users can query raw click events for their own URLs (paginated) | MUST |
| AN-05 | An aggregated analytics summary endpoint returns total clicks, time-series, browser/OS breakdown | SHOULD |
| AN-06 | IP addresses must be anonymized (hashed) before storage; raw IPs must not persist | MUST |
| AN-07 | Referrer domains are extracted and stored; full referrer URLs are not stored | SHOULD |

### 5.5 API Key Management

| ID | Requirement | Priority |
|---|---|---|
| AK-01 | Authenticated users can create named API keys | MUST |
| AK-02 | The raw API key (`ls_live_<secret>`) is displayed exactly once upon creation | MUST |
| AK-03 | Only a SHA-256 hash of the key is stored; the raw secret is never persisted | MUST |
| AK-04 | API keys can be revoked (soft delete); revoked keys must be immediately rejected | MUST |
| AK-05 | API keys can carry an optional expiration date | SHOULD |
| AK-06 | The last used timestamp is updated on successful authentication | SHOULD |
| AK-07 | A user can list their own API keys; only the key prefix and metadata are returned | MUST |

### 5.6 System Operations

| ID | Requirement | Priority |
|---|---|---|
| SY-01 | `GET /health` returns 200 OK if the process is alive (liveness probe) | MUST |
| SY-02 | `GET /ready` checks PostgreSQL and Redis connectivity (readiness probe) | MUST |
| SY-03 | The server must shut down gracefully within a configurable timeout | MUST |
| SY-04 | All in-flight HTTP requests must complete before shutdown; analytics queue must drain | MUST |

---

## 6. Non-Functional Requirements

### 6.1 Performance

| NFR | Target | Measurement |
|---|---|---|
| NFR-P01 | Redirect latency (cache hit) P50 | < 1 ms (app layer) |
| NFR-P02 | Redirect latency (cache hit) P99 | < 5 ms (app layer) |
| NFR-P03 | Zero heap allocations on cache-hit redirect path | Verified by `go test -bench` |
| NFR-P04 | URL creation P99 | < 50 ms (includes DB write) |
| NFR-P05 | Analytics event ingestion lag | < 5 s from redirect to DB persistence |
| NFR-P06 | Rate limit decision latency | < 2 ms (single Redis Lua round-trip) |

### 6.2 Scalability

| NFR | Requirement |
|---|---|
| NFR-S01 | The application must be stateless; any pod can serve any request |
| NFR-S02 | Rate limits are stored in Redis and are correct across multiple pods |
| NFR-S03 | PostgreSQL connection pool is configurable per pod (`DB_MAX_CONNS`) |
| NFR-S04 | The analytics batch size and flush interval are configurable |

### 6.3 Reliability

| NFR | Requirement |
|---|---|
| NFR-R01 | Redis unavailability must not cause redirect failures (fallback to PostgreSQL) |
| NFR-R02 | Analytics worker failure must not affect redirect latency or success rate |
| NFR-R03 | The server must recover from panics in HTTP handlers without crashing |
| NFR-R04 | Refresh token rotation must be atomic; no two simultaneous rotations for the same token |

### 6.4 Observability

| NFR | Requirement |
|---|---|
| NFR-O01 | All requests must carry a unique `X-Request-ID` header (generated if not supplied) |
| NFR-O02 | All log lines must be structured JSON in production |
| NFR-O03 | Logs must never contain passwords, JWT secrets, raw API keys, or raw IP addresses |
| NFR-O04 | Health and readiness probes return structured dependency status |

---

## 7. Security Requirements

### 7.1 Authentication and Secrets

| SEC | Requirement |
|---|---|
| SEC-01 | Passwords hashed with bcrypt, minimum cost factor 12 |
| SEC-02 | JWT signed with HS256 and a server-side secret (≥ 256 bits in production) |
| SEC-03 | Refresh tokens are SHA-256 hashed before database storage |
| SEC-04 | API key secrets are SHA-256 hashed; raw secrets are generated once and discarded |
| SEC-05 | API key format `ls_live_<random>` distinguishes keys from JWTs at the middleware layer |
| SEC-06 | The server refuses to start in production mode with a default/weak JWT secret |

### 7.2 Input Validation and SSRF

| SEC | Requirement |
|---|---|
| SEC-07 | All destination URLs must pass strict RFC 3986 parsing |
| SEC-08 | Destination URLs must use `http` or `https` scheme only |
| SEC-09 | Resolved destination IP addresses must not target RFC1918, loopback, link-local, or cloud metadata ranges |
| SEC-10 | Custom aliases must match `^[a-zA-Z0-9-]{3,50}$` |
| SEC-11 | Request bodies are limited to 1 MB |

### 7.3 HTTP Security

| SEC | Requirement |
|---|---|
| SEC-12 | `Strict-Transport-Security` header set on all responses |
| SEC-13 | `X-Content-Type-Options: nosniff` on all responses |
| SEC-14 | `X-Frame-Options: DENY` on all responses |
| SEC-15 | `Content-Security-Policy` set with restrictive defaults |
| SEC-16 | `Referrer-Policy: strict-origin-when-cross-origin` |
| SEC-17 | CORS origins configurable via environment variable |

### 7.4 Rate Limiting (Security Context)

| SEC | Requirement |
|---|---|
| SEC-18 | Auth endpoints limited to 10 RPM per IP to prevent credential stuffing |
| SEC-19 | Redirect endpoint limited to 1,000 RPM per IP to prevent abuse |
| SEC-20 | Rate limit state is stored in Redis and is consistent across all pods |

---

## 8. Data Requirements

### 8.1 Data Retention

| Entity | Retention Policy |
|---|---|
| Users | Until account deletion requested |
| URLs | Indefinite (soft delete preserves analytics FK integrity) |
| Refresh Tokens | Automatically expired after 7 days; expired tokens purged by maintenance job |
| Click Events | Configurable (default: indefinite; GDPR deletion support deferred to v2) |
| API Keys | Retained after revocation for audit log purposes |

### 8.2 Data Privacy

| Requirement |
|---|
| Raw IP addresses of redirect clients must not be stored |
| IP addresses are stored as a truncated, anonymized hash |
| Full User-Agent strings are parsed; browser, OS, and device type are stored; raw UA retained for debugging only |
| Full referrer URLs are not stored; only the registered domain is extracted and stored |

### 8.3 Database Constraints

All business invariants that can be expressed as database constraints must be expressed there and not rely solely on application-level validation. This includes:

- `users.email` UNIQUE
- `urls.short_code` UNIQUE (enforced by partial unique index)
- `api_keys.key_hash` UNIQUE
- `refresh_tokens.token_hash` UNIQUE
- All foreign keys with appropriate CASCADE or RESTRICT behavior

---

## 9. Integration Requirements

### 9.1 PostgreSQL

- Minimum version: 16
- Connection pooling via `pgxpool` with configurable min/max connections
- All queries use parameterized statements
- Migrations managed via sequential numbered SQL files (golang-migrate compatible)

### 9.2 Redis

- Minimum version: 7.0
- Used for: URL redirect cache, rate limit counters, analytics event queue
- All rate limit operations use atomic Lua scripts
- Redis key namespace: `ls:{feature}:{identifier}`
- TTLs set on all keys; no unbounded cache growth

### 9.3 External DNS / HTTPS

- Application does not fetch destination URLs at creation time (no SSRF risk from server-side fetch)
- IP-level SSRF protection is applied via DNS resolution at validation time

---

## 10. Constraints and Assumptions

### Constraints

| # | Constraint |
|---|---|
| C-01 | Backend only — no frontend or CDN in scope for v1.0 |
| C-02 | No cloud-provider-specific infrastructure (must run on any OCI-compliant runtime) |
| C-03 | No external analytics or third-party tracking integrations in v1.0 |
| C-04 | Single geographic region for v1.0 (no multi-region replication) |
| C-05 | No custom cryptography — only established Go standard library and audited packages |

### Assumptions

| # | Assumption |
|---|---|
| A-01 | PostgreSQL and Redis are available and reachable from the application pod |
| A-02 | TLS termination is handled by a load balancer or reverse proxy (nginx, Cloudflare) upstream |
| A-03 | The operator is responsible for backup and point-in-time recovery of PostgreSQL |
| A-04 | A reverse proxy injects `X-Forwarded-For`; the application trusts this header for IP extraction |

---

## 11. Acceptance Criteria

A v1.0 release is considered complete when:

- [ ] All `MUST` functional requirements in Section 5 are implemented and pass automated tests
- [ ] `go test -race ./...` passes with no race conditions detected
- [ ] `go test -bench ./...` confirms zero allocations on the redirect cache-hit path
- [ ] All security requirements in Section 7 are implemented; no plaintext secrets appear in logs
- [ ] OpenAPI specification in `docs/swagger/openapi.yaml` is consistent with the actual implementation
- [ ] Docker image builds successfully and the containerized stack passes health checks
- [ ] Migrations apply cleanly on a fresh database with no manual intervention
- [ ] Graceful shutdown test: in-flight requests complete before the process exits

---

## 12. Open Items

| ID | Item | Owner | Status |
|---|---|---|---|
| OI-01 | GDPR / data deletion support for click events | Engineering | Deferred to v2 |
| OI-02 | Admin role enforcement (currently role field exists but is not used in authorization) | Engineering | Deferred to v2 |
| OI-03 | Webhook on click event threshold | Product | Under consideration |
| OI-04 | Multi-region PostgreSQL read replica routing | SRE | Deferred |
| OI-05 | Frontend dashboard | Product | Out of scope v1 |
| OI-06 | Geo-IP resolution without external dependency | Engineering | Under evaluation |

---

*End of Business Requirements Specification*
