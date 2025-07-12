// Package health provides health check functionality for the Keplor Core API.
// It includes health status reporting, system checks, and readiness/liveness endpoints
// for monitoring the application's operational state and dependencies.
//
// The package is organized into the following components:
//   - DTOs: Request and response data structures for health checks
//   - Handlers: HTTP request handlers for health endpoints
//   - Service: Business logic implementation for health status
//   - Utilities: Health-specific helper functions and system checks
//
// Example usage:
//
//	healthService := health.NewHealthService(db, logger)
//	response := healthService.GetHealth(ctx)
//
// Dependencies:
//   - common/utils: Utility functions for system checks and time operations
//   - time: Time operations for health check timestamps
package health

import (
	"time"
)

// SystemHealthMetrics represents system-level health metrics.
// It contains information about CPU, memory, and other system resources.
//
// Fields:
//   - CPUUsage: CPU usage percentage
//   - MemoryUsage: Memory usage in bytes
//   - DiskUsage: Disk usage in bytes
//   - NumGoroutine: Number of active goroutines
//   - LastUpdated: Time when metrics were last updated
//
// Example:
//
//	metrics := &SystemHealthMetrics{
//	    CPUUsage:     0.23,
//	    MemoryUsage:  104857600,
//	    DiskUsage:    524288000,
//	    NumGoroutine: 32,
//	    LastUpdated:  time.Now(),
//	}
type SystemHealthMetrics struct {
	CPUUsage     float64   `json:"cpu_usage"`
	MemoryUsage  uint64    `json:"memory_usage"`
	DiskUsage    uint64    `json:"disk_usage"`
	NumGoroutine int       `json:"num_goroutine"`
	LastUpdated  time.Time `json:"last_updated"`
}
