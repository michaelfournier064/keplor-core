package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	tokenport "github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/golang-jwt/jwt/v5"
)

type stubTokenService struct {
	validateErr error
}

func (s *stubTokenService) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	return "", nil
}
func (s *stubTokenService) ValidateToken(ctx context.Context, token, tokenType string) (*tokenport.Token, error) {
	if s.validateErr != nil {
		return nil, s.validateErr
	}
	return &tokenport.Token{Token: token, UserID: "u", Type: tokenType, ExpiresAt: time.Now().Add(time.Hour).UnixMilli()}, nil
}
func (s *stubTokenService) DeleteToken(ctx context.Context, token string) error      { return nil }
func (s *stubTokenService) DeleteAllTokens(ctx context.Context, userID string) error { return nil }

func TestJWTAuthMiddlewareValid(t *testing.T) {
	svc := &stubTokenService{}
	mw := JWTAuthMiddleware("secret", svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Context().Value(utils.MiddlewareContextKey()).(string)
		jti := r.Context().Value(utils.MiddlewareSessionKey()).(string)
		if id != "1" || jti != "sess" {
			t.Fatalf("context not set")
		}
		w.WriteHeader(http.StatusOK)
	}))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": "1", "jti": "sess", "exp": time.Now().Add(time.Hour).Unix()})
	ts, _ := token.SignedString([]byte("secret"))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+ts)
	w := httptest.NewRecorder()
	mw.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("%d", w.Code)
	}
}

func TestJWTAuthMiddlewareInvalidSession(t *testing.T) {
	svc := &stubTokenService{validateErr: errors.ErrInvalidOrExpiredToken}
	mw := JWTAuthMiddleware("secret", svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": "1", "jti": "bad", "exp": time.Now().Add(time.Hour).Unix()})
	ts, _ := token.SignedString([]byte("secret"))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+ts)
	w := httptest.NewRecorder()
	mw.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("%d", w.Code)
	}
}

func TestJWTAuthMiddlewareMissingJTI(t *testing.T) {
	svc := &stubTokenService{}
	mw := JWTAuthMiddleware("secret", svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": "1", "exp": time.Now().Add(time.Hour).Unix()})
	ts, _ := token.SignedString([]byte("secret"))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+ts)
	w := httptest.NewRecorder()
	mw.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("%d", w.Code)
	}
}
