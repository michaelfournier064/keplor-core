package service

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"

	errorspkg "github.com/KeplorStudios/keplor-core/internal/common/errors"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/brianvoe/gofakeit/v7"
)

type fakeEmailService struct {
	to      string
	subject string
	body    string
	err     error
}

func (f *fakeEmailService) SendEmail(to, subject, body string) error {
	f.to = to
	f.subject = subject
	f.body = body
	return f.err
}

type fakeTokenService struct {
	token     string
	err       error
	userID    string
	tokenType string
	expires   time.Duration
}

func (f *fakeTokenService) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	f.userID = userID
	f.tokenType = tokenType
	f.expires = expiresIn
	return f.token, f.err
}

func (f *fakeTokenService) ValidateToken(ctx context.Context, token, tokenType string) (*tokenport.Token, error) {
	return nil, nil
}
func (f *fakeTokenService) DeleteToken(ctx context.Context, token string) error      { return nil }
func (f *fakeTokenService) DeleteAllTokens(ctx context.Context, userID string) error { return nil }

func TestServiceSendTokenEmailSuccess(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)

	os.Setenv("BASE_DOMAIN", "example.com")

	email := &fakeEmailService{}
	token := &fakeTokenService{token: "tok"}
	svc := NewService(email, token)

	if err := svc.SendTokenEmail(context.Background(), "u", "user@example.com", "reset", "Subj", "Click %s", time.Minute); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if email.to != "user@example.com" || email.subject != "Subj" {
		t.Fatalf("unexpected email args: %#v", email)
	}

	expectedBody := "Click https://example.com/reset/tok"
	if email.body != expectedBody {
		t.Fatalf("body=%s", email.body)
	}

	if token.userID != "u" || token.tokenType != "reset" || token.expires != time.Minute {
		t.Fatalf("token args not recorded: %#v", token)
	}
}

func TestServiceSendTokenEmailTokenErr(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)

	email := &fakeEmailService{}
	token := &fakeTokenService{err: errors.New("boom")}
	svc := NewService(email, token)

	err := svc.SendTokenEmail(context.Background(), "u", "user@example.com", "verify", "S", "T %s", time.Minute)
	if err == nil {
		t.Fatal("expected error")
	}
	status, msg := errorspkg.ToHTTPResponse(err)
	if status != http.StatusInternalServerError || msg != "send token email: generate token error" {
		t.Fatalf("unexpected http error: %d %s", status, msg)
	}
	if email.to != "" {
		t.Fatalf("email should not be sent")
	}
}

func TestServiceSendTokenEmailSendErr(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)

	os.Setenv("BASE_DOMAIN", "example.com")
	email := &fakeEmailService{err: errors.New("fail")}
	token := &fakeTokenService{token: "tok"}
	svc := NewService(email, token)

	err := svc.SendTokenEmail(context.Background(), "u", "u@example.com", "reset", "sub", "tmpl %s", time.Second)
	if !errors.Is(err, email.err) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestServiceSendPlainEmailSuccess(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)

	email := &fakeEmailService{}
	token := &fakeTokenService{}
	svc := NewService(email, token)

	if err := svc.SendPlainEmail(context.Background(), "user@example.com", "Hello", "Hi"); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if email.to != "user@example.com" || email.subject != "Hello" || email.body != "Hi" {
		t.Fatalf("bad args: %#v", email)
	}
}

func TestServiceSendPlainEmailError(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)

	email := &fakeEmailService{err: errors.New("fail")}
	token := &fakeTokenService{}
	svc := NewService(email, token)

	err := svc.SendPlainEmail(context.Background(), "user@example.com", "Hello", "Hi")
	if !errors.Is(err, email.err) {
		t.Fatalf("unexpected error: %v", err)
	}
}
