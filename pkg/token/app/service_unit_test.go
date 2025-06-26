package token

import (
	crand "crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

type badReader struct{}

func (badReader) Read(b []byte) (int, error) { return 0, errors.New("rand") }

func TestGenerateTokenFailure(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	_, _, err := generateToken(badReader{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateTokenSuccess(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	plain, hashed, err := generateToken(crand.Reader)
	if err != nil || plain == "" || hashed == "" {
		t.Fatalf("unexpected %v", err)
	}
	if len(hashed) == 0 {
		t.Fatal("empty hash")
	}
}
