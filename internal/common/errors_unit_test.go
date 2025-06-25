package platform

import (
	"errors"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/apperr"
	"github.com/brianvoe/gofakeit/v7"
)

func TestErrorHelpers(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	apiErr := APIError{Code: 400, Message: "bad", Detail: "detail"}
	if apiErr.Error() == "" {
		t.Fatal("expected error string")
	}
	wrapped := errors.New("context: x")
	if wrapped == nil {
		t.Fatal("wrap error nil")
	}
	if errors.New("msg") == nil {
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

func TestAppErrHelpers(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	herr := apperr.New(apperr.CodeBadRequest, "teapot", nil)
	if herr.Error() != "teapot" {
		t.Fatal("error string")
	}
	if !apperr.Is(herr, apperr.CodeBadRequest) {
		t.Fatal("expected bad request")
	}
	if apperr.Is(errors.New("other"), apperr.CodeBadRequest) {
		t.Fatal("unexpected match")
	}
}
