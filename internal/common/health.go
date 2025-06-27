package common

import (
	"net/http"
)

// HealthCheck returns true if the application is healthy.
func HealthCheck() bool {
	return true
}

// HealthHandler responds to HTTP health check requests with a 200 OK status and "OK" body.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
		return
	}
}
