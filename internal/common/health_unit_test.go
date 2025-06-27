package common

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

type errWriter struct{ http.ResponseWriter }

func (e *errWriter) Write(b []byte) (int, error) { return 0, errors.New("write fail") }

func TestHealthCheck(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	if !HealthCheck() {
		t.Fatal("not healthy")
	}
}

func TestHealthHandler(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	r := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	HealthHandler(w, r)
	if w.Code != http.StatusOK || w.Body.String() != "OK" {
		t.Fatalf("unexpected %d %s", w.Code, w.Body.String())
	}

	r2 := httptest.NewRequest(http.MethodPost, "/health", bytes.NewBuffer(nil))
	w2 := httptest.NewRecorder()
	HealthHandler(w2, r2)
	if w2.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 got %d", w2.Code)
	}

	r3 := httptest.NewRequest(http.MethodGet, "/health", nil)
	w3 := &errWriter{httptest.NewRecorder()}
	HealthHandler(w3, r3)
}
