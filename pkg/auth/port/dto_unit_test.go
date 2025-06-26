package port

import (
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

func TestRegisterRequestValidate(t *testing.T) {
	seed(t)
	r := &RegisterRequest{Email: gofakeit.Email(), Username: "user123", Password: "Password1"}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	r.Email = ""
	if r.Validate() == nil {
		t.Fatal("expected error")
	}
}

func TestVerifyEmailRequestValidate(t *testing.T) {
	seed(t)
	v := &VerifyEmailRequest{Token: "tok"}
	if err := v.Validate(); err != nil {
		t.Fatal(err)
	}
	v.Token = ""
	if v.Validate() == nil {
		t.Fatal("expected error")
	}
}

func TestLoginRequestValidate(t *testing.T) {
	seed(t)
	l := &LoginRequest{Identifier: gofakeit.Email(), Password: "Password1"}
	if l.Validate() != nil {
		t.Fatal("valid should pass")
	}
	l.Identifier = ""
	if l.Validate() == nil {
		t.Fatal("expected error")
	}
}

func TestForgotAndResetValidate(t *testing.T) {
	seed(t)
	f := &ForgotPasswordRequest{Email: gofakeit.Email()}
	if f.Validate() != nil {
		t.Fatal("valid")
	}
	f.Email = ""
	if f.Validate() == nil {
		t.Fatal("err")
	}

	r := &ResetPasswordRequest{Token: "tok", NewPassword: "Password1"}
	if r.Validate() != nil {
		t.Fatal("valid")
	}
	r.NewPassword = "short"
	if r.Validate() == nil {
		t.Fatal("err")
	}
}
