package httpserver_test

import (
	"net/http"
	"testing"

	"github.com/KeplorStudios/keplor-core/internal/health"
)

func TestHealthEndpointsIntegration(t *testing.T) {
	t.Run("GET /api/v1/health", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodGet, testAPIBasePath+"/health", nil, "")
		response := assertAPISuccess[health.HealthResponse](t, recorder, http.StatusOK)

		if response.Data.Status != health.StatusHealthy {
			t.Fatalf("expected healthy status, got %q", response.Data.Status)
		}
		if response.Data.Checks["database"].Status != health.StatusHealthy {
			t.Fatalf("expected healthy database check, got %q", response.Data.Checks["database"].Status)
		}
	})

	t.Run("GET /api/v1/health/simple", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodGet, testAPIBasePath+"/health/simple", nil, "")
		requireStatus(t, recorder, http.StatusOK)
		if body := recorder.Body.String(); body != "OK" {
			t.Fatalf("expected OK body, got %q", body)
		}
	})

	t.Run("GET /api/v1/health/ready", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodGet, testAPIBasePath+"/health/ready", nil, "")
		response := assertAPISuccess[map[string]string](t, recorder, http.StatusOK)

		if response.Data["status"] != "ready" {
			t.Fatalf("expected ready status, got %q", response.Data["status"])
		}
	})

	t.Run("GET /api/v1/health/live", func(t *testing.T) {
		h := newIntegrationHarness(t)

		recorder := h.request(t, http.MethodGet, testAPIBasePath+"/health/live", nil, "")
		requireStatus(t, recorder, http.StatusOK)
		if body := recorder.Body.String(); body != "ALIVE" {
			t.Fatalf("expected ALIVE body, got %q", body)
		}
	})
}
