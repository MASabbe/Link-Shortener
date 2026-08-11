# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Install build essentials and CA certificates
RUN apk add --no-cache git ca-certificates tzdata

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Compile optimized static binaries
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X 'link-shortener/internal/config.Version=1.0.0'" \
    -trimpath \
    -o /bin/link-shortener ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /bin/migrate ./cmd/migrate

# ==============================================================================
# Final Runtime Stage
# ==============================================================================
FROM alpine:3.21

# Install CA certificates for HTTPS/SSL connections (e.g. Supabase)
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 appgroup \
    && adduser -u 10001 -G appgroup -D -H -s /sbin/nologin appuser

WORKDIR /app

# Copy compiled binaries from builder
COPY --from=builder /bin/link-shortener /app/link-shortener
COPY --from=builder /bin/migrate /app/migrate
COPY --from=builder /src/migrations /app/migrations

# Set correct ownership
RUN chown -R appuser:appgroup /app

# Run as non-root user
USER appuser

# Expose HTTP port
EXPOSE 8080

# Run binary directly to receive SIGTERM/SIGINT
ENTRYPOINT ["/app/link-shortener"]
