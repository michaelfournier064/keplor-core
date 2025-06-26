package platform

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func TestNowUTC(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	before := time.Now().UTC().Truncate(time.Second)
	now := NowUTC()
	if now.Before(before) || now.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("unexpected time: %v", now)
	}
}

func TestIsValidEmail(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	valid := gofakeit.Email()
	if !IsValidEmail(valid) {
		t.Fatalf("expected valid email")
	}
	if IsValidEmail("invalid@@") {
		t.Fatalf("expected invalid email")
	}
}

func TestIsValidPassword(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	if !IsValidPassword(gofakeit.Password(true, true, true, true, false, 8)) {
		t.Fatalf("expected valid password")
	}
	if IsValidPassword("short") {
		t.Fatalf("expected invalid password")
	}
}

func TestIsValidUsername(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	if !IsValidUsername("user_name123") {
		t.Fatalf("expected valid username")
	}
	if IsValidUsername("no") {
		t.Fatalf("expected invalid username")
	}
}
