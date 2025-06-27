package common

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func TestErrorHelpers(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	apiErr := NewAPIError(400, "bad", "detail")
	if apiErr.Error() == "" {
		t.Fatal("expected error string")
	}
	wrapped := WrapError("context", errors.New("x"))
	if wrapped == nil {
		t.Fatal("wrap error nil")
	}
	if New("msg") == nil {
		t.Fatal("expected error")
	}
}

func TestValidationAndBusinessErrors(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	verr := &ValidationError{Field: "f", Message: "m"}
	if verr.Error() != "f: m" {
		t.Fatalf("unexpected: %s", verr.Error())
	}
	berr := &BusinessError{Reason: "r"}
	if berr.Error() != "r" {
		t.Fatalf("unexpected: %s", berr.Error())
	}
	if SanitizeError(verr) != "m" {
		t.Fatal("sanitize validation")
	}
	if SanitizeError(berr) != "r" {
		t.Fatal("sanitize business")
	}
	if SanitizeError(errors.New("x")) != "An unexpected error occurred." {
		t.Fatal("sanitize default")
	}
}

func TestHTTPErrorHelpers(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	herr := NewHTTPError(418, "teapot", nil)
	if herr.Error() != "teapot" {
		t.Fatal("error string")
	}
	status, msg := ToHTTPResponse(herr)
	if status != 418 || msg != "teapot" {
		t.Fatalf("unexpected http resp %d %s", status, msg)
	}
	status, _ = ToHTTPResponse(errors.New("other"))
	if status != http.StatusInternalServerError {
		t.Fatalf("unexpected %d", status)
	}
}
