// Package health provides health check functionality for the Keplor Core API.
// It includes health status reporting, system checks, and readiness/liveness endpoints.
package health

import (
	"context"
	"sync"
	"time"

	"github.com/KeplorStudios/keplor-core/common/logger"
	"gorm.io/gorm"
)

// HealthStatus represents the status of a health check.
// It defines the possible states a health check can be in.
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"   // All checks passing
	StatusUnhealthy HealthStatus = "unhealthy" // Critical checks failing
	StatusDegraded  HealthStatus = "degraded"  // Some checks failing but not critical
)

// HealthCheckResult represents a single health check result.
// It contains the outcome and metadata for an individual health check.
//
// Fields:
//   - Name: Unique identifier for the health check
//   - Status: Current status of the health check
//   - Message: Human-readable description of the check result
//   - Duration: Time taken to perform the check
//   - LastChecked: Timestamp when the check was performed
//   - Error: Error message if the check failed
type HealthCheckResult struct {
	Name        string       `json:"name"`               // Unique identifier for the health check
	Status      HealthStatus `json:"status"`             // Current status of the health check
	Message     string       `json:"message,omitempty"`  // Human-readable description
	Duration    string       `json:"duration,omitempty"` // Time taken to perform the check
	LastChecked time.Time    `json:"last_checked"`       // Timestamp when check was performed
	Error       string       `json:"error,omitempty"`    // Error message if check failed
}

// HealthResponse represents the overall health status.
// It provides a comprehensive view of all health checks and system status.
//
// Fields:
//   - Status: Overall health status of the system
//   - Timestamp: When the health check was performed
//   - Version: Application version
//   - Uptime: How long the application has been running
//   - Checks: Individual health check results
//   - Summary: Summary statistics of all checks
type HealthResponse struct {
	Status    HealthStatus                 `json:"status"`    // Overall health status
	Timestamp time.Time                    `json:"timestamp"` // When health check was performed
	Version   string                       `json:"version"`   // Application version
	Uptime    string                       `json:"uptime"`    // Application uptime
	Checks    map[string]HealthCheckResult `json:"checks"`    // Individual check results
	Summary   HealthSummary                `json:"summary"`   // Summary statistics
}

// HealthSummary provides a summary of health check results.
// It contains counts of different health check statuses for quick assessment.
//
// Fields:
//   - Total: Total number of health checks performed
//   - Healthy: Number of checks with healthy status
//   - Unhealthy: Number of checks with unhealthy status
//   - Degraded: Number of checks with degraded status
type HealthSummary struct {
	Total     int `json:"total"`     // Total number of health checks
	Healthy   int `json:"healthy"`   // Number of healthy checks
	Unhealthy int `json:"unhealthy"` // Number of unhealthy checks
	Degraded  int `json:"degraded"`  // Number of degraded checks
}

// Service handles health checking logic.
// It manages health checks, performs concurrent health assessments, and provides overall system health status.
type Service struct {
	db     *gorm.DB                 // Database connection for health checks
	log    logger.Logger            // Application logger
	start  time.Time                // Application start time for uptime calculation
	checks map[string]HealthChecker // Registered health checks
	mu     sync.RWMutex             // Mutex for thread-safe check registration
}

// HealthChecker defines the interface for health checks.
// It provides a standardized way to implement custom health checks.
type HealthChecker interface {
	// Check performs the health check and returns the result.
	// The context can be used for timeout and cancellation.
	Check(ctx context.Context) HealthCheckResult
}

// NewHealthService creates a new health service with the given database connection and logger.
//
// Parameters:
//   - db: Database connection for health checks
//   - log: Application logger for health check logging
//
// Returns:
//   - *Service: Initialized health service with default checks registered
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

// registerCheck registers a new health check.
//
// Parameters:
//   - name: Name of the health check
//   - checker: Health checker implementation
func (s *Service) registerCheck(name string, checker HealthChecker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks[name] = checker
}

// GetHealth performs all health checks and returns the overall status.
// It runs all registered health checks concurrently with proper timeout handling.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//
// Returns:
//   - HealthResponse: Comprehensive health status with all check results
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
	for _, result := range results {
		switch result.Status {
		case StatusHealthy:
			summary.Healthy++
		case StatusUnhealthy:
			summary.Unhealthy++
		case StatusDegraded:
			summary.Degraded++
		}
	}

	// Determine overall status
	var overallStatus HealthStatus
	if summary.Unhealthy > 0 {
		overallStatus = StatusUnhealthy
	} else if summary.Degraded > 0 {
		overallStatus = StatusDegraded
	} else {
		overallStatus = StatusHealthy
	}

	return HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Version:   "1.0.0", // TODO: Get from config
		Uptime:    time.Since(s.start).String(),
		Checks:    results,
		Summary:   summary,
	}
}

// IsHealthy checks if the system is healthy by performing a quick health assessment.
// It returns true if all critical health checks pass, false otherwise.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//
// Returns:
//   - bool: True if system is healthy, false otherwise
func (s *Service) IsHealthy(ctx context.Context) bool {
	health := s.GetHealth(ctx)
	return health.Status == StatusHealthy
}

// DatabaseHealthCheck implements health checking for database connectivity.
// It verifies that the database connection is working properly.
type DatabaseHealthCheck struct {
	db *gorm.DB // Database connection to check
}

// Check performs a database health check by executing a simple query.
// It verifies that the database connection is working and responsive.
//
// Parameters:
//   - ctx: Context for timeout and cancellation control
//
// Returns:
//   - HealthCheckResult: Database health check result
func (d *DatabaseHealthCheck) Check(ctx context.Context) HealthCheckResult {
	start := time.Now()

	var result int
	err := d.db.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error

	duration := time.Since(start)

	if err != nil {
		return HealthCheckResult{
			Name:        "database",
			Status:      StatusUnhealthy,
			Message:     "Database connection failed",
			Duration:    duration.String(),
			LastChecked: time.Now(),
			Error:       err.Error(),
		}
	}

	return HealthCheckResult{
		Name:        "database",
		Status:      StatusHealthy,
		Message:     "Database connection is healthy",
		Duration:    duration.String(),
		LastChecked: time.Now(),
	}
}
