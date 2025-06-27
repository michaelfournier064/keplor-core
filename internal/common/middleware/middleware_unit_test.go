package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func seed(t *testing.T) {
	s := time.Now().UnixNano()
	if err := gofakeit.Seed(s); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", s)
}

func dummy(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func TestRateLimitMiddleware(t *testing.T) {
	seed(t)
	handler := RateLimitMiddleware(1, time.Second)(http.HandlerFunc(dummy))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("%d", w.Code)
	}
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("%d", w2.Code)
	}
}

func TestCORSSecurity(t *testing.T) {
	seed(t)
	handler := CORSMiddleware(SecurityHeadersMiddleware(http.HandlerFunc(dummy)))
	r := httptest.NewRequest(http.MethodOptions, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("%d", w.Code)
	}
}

func TestBruteForceProtection(t *testing.T) {
	seed(t)
	handler := BruteForceProtectionMiddleware(1, time.Second)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("%d", w2.Code)
	}
}

func TestMetricsMiddleware(t *testing.T) {
	seed(t)
	handler := MetricsMiddleware(http.HandlerFunc(dummy))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("%d", w.Code)
	}
}
