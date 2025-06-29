package health

import (
	"net/http"

	"github.com/KeplorStudios/keplor-core/common/api"
	"github.com/KeplorStudios/keplor-core/common/logger"
	"gorm.io/gorm"
)

// HTTPHandler handles HTTP requests for health check endpoints.
// It provides comprehensive health monitoring for the application and its dependencies.
type HTTPHandler struct {
	svc *Service
	log logger.Logger
}

// NewHTTPHandler creates a new health HTTP handler with the given database connection and logger.
// It initializes the health service and handler for monitoring application health.
func NewHTTPHandler(db *gorm.DB, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{
		svc: NewHealthService(db, log),
		log: log,
	}
}

// HealthHandler responds to HTTP health check requests with comprehensive health information.
// It provides detailed status of all application components and dependencies.
func (h *HTTPHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.WriteValidationError(w, "method", "Only GET method is allowed", "METHOD_NOT_ALLOWED")
		return
	}

	health := h.svc.GetHealth(r.Context())

	statusCode := http.StatusOK
	if health.Status == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	} else if health.Status == "degraded" {
		statusCode = http.StatusOK
	}

	api.WriteJSON(w, statusCode, api.APIResponse[HealthResponse]{
		Success: health.Status == StatusHealthy,
		Message: "Health check completed",
		Data:    health,
		Meta: &api.MetaInfo{
			Timestamp: health.Timestamp,
			Version:   health.Version,
		},
	})
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Health check completed",
		"status", health.Status,
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// SimpleHealthHandler provides a simple health check for load balancers and monitoring systems.
// It returns a basic "OK" or "UNHEALTHY" response without detailed information.
func (h *HTTPHandler) SimpleHealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.WriteValidationError(w, "method", "Only GET method is allowed", "METHOD_NOT_ALLOWED")
		return
	}

	if !h.svc.IsHealthy(r.Context()) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := w.Write([]byte("UNHEALTHY")); err != nil {
			requestCtx := api.GetRequestContext(r)
			h.log.Error("Failed to write simple health response",
				"error", err,
				"request_id", requestCtx.RequestID,
				"ip", requestCtx.IP)
		}
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Failed to write simple health response",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
	}
}

// ReadinessHandler checks if the service is ready to accept traffic.
// It verifies that all critical dependencies are available and functioning.
func (h *HTTPHandler) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.WriteValidationError(w, "method", "Only GET method is allowed", "METHOD_NOT_ALLOWED")
		return
	}

	health := h.svc.GetHealth(r.Context())

	databaseCheck, exists := health.Checks["database"]
	if !exists || databaseCheck.Status != StatusHealthy {
		api.WriteInternalServerError(w, "Database is not available", "DATABASE_UNHEALTHY")
		return
	}

	api.WriteSuccess[interface{}](w, http.StatusOK, map[string]string{
		"status":  "ready",
		"message": "Service is ready to accept traffic",
	}, "Service is ready to accept traffic")
	requestCtx := api.GetRequestContext(r)
	h.log.Info("Readiness check completed",
		"status", "ready",
		"request_id", requestCtx.RequestID,
		"ip", requestCtx.IP)
}

// LivenessHandler checks if the service is alive and responding.
// It provides a basic liveness check for container orchestration systems.
func (h *HTTPHandler) LivenessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.WriteValidationError(w, "method", "Only GET method is allowed", "METHOD_NOT_ALLOWED")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("ALIVE")); err != nil {
		requestCtx := api.GetRequestContext(r)
		h.log.Error("Failed to write liveness response",
			"error", err,
			"request_id", requestCtx.RequestID,
			"ip", requestCtx.IP)
	}
}
