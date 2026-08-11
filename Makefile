.PHONY: run test test-race build migrate-up migrate-down migrate-status docker-up docker-down

# Run the API server locally
run:
	go run cmd/server/main.go

# Run all unit and feature tests
test:
	go test -v ./...

# Run tests with race detection
test-race:
	go test -v -race ./...

# Build binary
build:
	go build -o bin/server cmd/server/main.go
	go build -o bin/migrate cmd/migrate/main.go

# Database Migrations
migrate-up:
	go run cmd/migrate/main.go -action up

migrate-down:
	go run cmd/migrate/main.go -action down

migrate-status:
	go run cmd/migrate/main.go -action status

# Docker Compose Local Stack
docker-up:
	docker compose -f deployments/docker-compose.yml up -d --build

docker-down:
	docker compose -f deployments/docker-compose.yml down
