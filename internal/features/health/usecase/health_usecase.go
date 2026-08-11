package usecase

import (
	"context"
	"time"
)

// Pinger defines the interface for verifying dependency connectivity.
type Pinger interface {
	Ping(ctx context.Context) error
}

// DependencyStatus represents the health of a single backend dependency.
type DependencyStatus struct {
	Status  string `json:"status"` // "up" or "down"
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ReadinessReport contains the overall status of all required dependencies.
type ReadinessReport struct {
	Status       string                      `json:"status"` // "healthy" or "unhealthy"
	Dependencies map[string]DependencyStatus `json:"dependencies"`
}

// HealthUseCase coordinates health and readiness checks.
type HealthUseCase struct {
	postgres Pinger
	redis    Pinger
}

// NewHealthUseCase creates a new health use case.
func NewHealthUseCase(postgres Pinger, redis Pinger) *HealthUseCase {
	return &HealthUseCase{
		postgres: postgres,
		redis:    redis,
	}
}

// CheckReadiness performs active pings against PostgreSQL and Redis.
func (uc *HealthUseCase) CheckReadiness(ctx context.Context) (ReadinessReport, bool) {
	report := ReadinessReport{
		Status:       "healthy",
		Dependencies: make(map[string]DependencyStatus),
	}
	allHealthy := true

	// Check PostgreSQL
	if uc.postgres != nil {
		start := time.Now()
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := uc.postgres.Ping(pingCtx)
		cancel()

		if err != nil {
			allHealthy = false
			report.Dependencies["postgres"] = DependencyStatus{
				Status: "down",
				Error:  err.Error(),
			}
		} else {
			report.Dependencies["postgres"] = DependencyStatus{
				Status:  "up",
				Latency: time.Since(start).String(),
			}
		}
	}

	// Check Redis
	if uc.redis != nil {
		start := time.Now()
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := uc.redis.Ping(pingCtx)
		cancel()

		if err != nil {
			allHealthy = false
			report.Dependencies["redis"] = DependencyStatus{
				Status: "down",
				Error:  err.Error(),
			}
		} else {
			report.Dependencies["redis"] = DependencyStatus{
				Status:  "up",
				Latency: time.Since(start).String(),
			}
		}
	}

	if !allHealthy {
		report.Status = "unhealthy"
	}

	return report, allHealthy
}
