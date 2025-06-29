package health

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/KeplorStudios/keplor-core/common/logger"
	"gorm.io/gorm"
)

// HealthStatus represents the status of a health check
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
)

// HealthCheckResult represents a single health check result
type HealthCheckResult struct {
	Name        string       `json:"name"`
	Status      HealthStatus `json:"status"`
	Message     string       `json:"message,omitempty"`
	Duration    string       `json:"duration,omitempty"`
	LastChecked time.Time    `json:"last_checked"`
	Error       string       `json:"error,omitempty"`
}

// HealthResponse represents the overall health status
type HealthResponse struct {
	Status    HealthStatus                 `json:"status"`
	Timestamp time.Time                    `json:"timestamp"`
	Version   string                       `json:"version"`
	Uptime    string                       `json:"uptime"`
	Checks    map[string]HealthCheckResult `json:"checks"`
	Summary   HealthSummary                `json:"summary"`
}

// HealthSummary provides a summary of health check results
type HealthSummary struct {
	Total     int `json:"total"`
	Healthy   int `json:"healthy"`
	Unhealthy int `json:"unhealthy"`
	Degraded  int `json:"degraded"`
}

// Service handles health checking logic
type Service struct {
	db     *gorm.DB
	log    logger.Logger
	start  time.Time
	checks map[string]HealthChecker
	mu     sync.RWMutex
}

// HealthChecker defines the interface for health checks
type HealthChecker interface {
	Check(ctx context.Context) HealthCheckResult
}

// NewHealthService creates a new health service
func NewHealthService(db *gorm.DB, log logger.Logger) *Service {
	svc := &Service{
		db:     db,
		log:    log,
		start:  time.Now(),
		checks: make(map[string]HealthChecker),
	}

	// Register default health checks
	svc.registerCheck("database", &DatabaseHealthCheck{db: db})

	return svc
}

// registerCheck registers a new health check
func (s *Service) registerCheck(name string, checker HealthChecker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[name] = checker
}

// GetHealth performs all health checks and returns the overall status
func (s *Service) GetHealth(ctx context.Context) HealthResponse {
	s.mu.RLock()
	checks := make(map[string]HealthChecker)
	for k, v := range s.checks {
		checks[k] = v
	}
	s.mu.RUnlock()

	results := make(map[string]HealthCheckResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Run all health checks concurrently
	for name, checker := range checks {
		wg.Add(1)
		go func(name string, checker HealthChecker) {
			defer wg.Done()

			checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			start := time.Now()
			result := checker.Check(checkCtx)
			result.Duration = time.Since(start).String()
			result.LastChecked = time.Now()

			mu.Lock()
			results[name] = result
			mu.Unlock()
		}(name, checker)
	}

	wg.Wait()

	// Calculate summary
	summary := HealthSummary{Total: len(results)}
	for _, check := range results {
		switch check.Status {
		case StatusHealthy:
			summary.Healthy++
		case StatusUnhealthy:
			summary.Unhealthy++
		case StatusDegraded:
			summary.Degraded++
		}
	}

	// Determine overall status
	overallStatus := StatusHealthy
	if summary.Unhealthy > 0 {
		overallStatus = StatusUnhealthy
	} else if summary.Degraded > 0 {
		overallStatus = StatusDegraded
	}

	return HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Version:   "1.0.0", // This could be injected from build info
		Uptime:    time.Since(s.start).String(),
		Checks:    results,
		Summary:   summary,
	}
}

// IsHealthy returns true if all critical health checks pass
func (s *Service) IsHealthy(ctx context.Context) bool {
	health := s.GetHealth(ctx)
	return health.Status == StatusHealthy
}

// --- Health Check Implementations ---

// DatabaseHealthCheck checks database connectivity
type DatabaseHealthCheck struct {
	db *gorm.DB
}

// Check performs a database health check
func (d *DatabaseHealthCheck) Check(ctx context.Context) HealthCheckResult {
	result := HealthCheckResult{
		Name: "database",
	}

	// Test database connection with a simple query
	var version string
	err := d.db.WithContext(ctx).Raw("SELECT version()").Scan(&version).Error

	if err != nil {
		result.Status = StatusUnhealthy
		result.Error = err.Error()
		result.Message = "Database connection failed"
		return result
	}

	result.Status = StatusHealthy
	result.Message = fmt.Sprintf("Database connected successfully, version: %s", version)
	return result
}
