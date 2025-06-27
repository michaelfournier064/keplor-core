package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/token"
	"github.com/KeplorStudios/keplor-core/internal/token/port"
	"github.com/google/uuid"
)

// Service handles token operations.
type Service interface {
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*port.Token, error)
	DeleteToken(ctx context.Context, plainToken string) error
	DeleteAllTokens(ctx context.Context, userID string) error
}

type service struct {
	repo port.Repository
}

// NewService creates a token service.
func NewService(repo port.Repository) Service {
	return &service{repo: repo}
}

func generateToken(r io.Reader) (string, string, error) {
	b := make([]byte, 32)
	if _, err := r.Read(b); err != nil {
		return "", "", errors.NewHTTPError(http.StatusInternalServerError, "generate token: random bytes", err)
	}
	plain := base64.URLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(hash[:]), nil
}

func (s *service) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	plain, hashed, err := generateToken(rand.Reader)
	if err != nil {
		return "", err
	}
	t := &port.Token{
		ID:        uuid.NewString(),
		Token:     hashed,
		UserID:    userID,
		Type:      tokenType,
		ExpiresAt: time.Now().Add(expiresIn).UnixMilli(),
	}
	if err := s.repo.Save(ctx, t); err != nil {
		return "", errors.NewHTTPError(http.StatusInternalServerError, "generate token: repo save", err)
	}
	return plain, nil
}

func (s *service) ValidateToken(ctx context.Context, plainToken, tokenType string) (*port.Token, error) {
	hash := sha256.Sum256([]byte(plainToken))
	hashedToken := hex.EncodeToString(hash[:])
	t, err := s.repo.Find(ctx, hashedToken, tokenType)
	if err != nil || t == nil || t.ExpiresAtTime().Before(time.Now()) {
		return nil, errors.ErrInvalidOrExpiredToken
	}
	return t, nil
}

func (s *service) DeleteToken(ctx context.Context, plainToken string) error {
	hash := sha256.Sum256([]byte(plainToken))
	return s.repo.Delete(ctx, hex.EncodeToString(hash[:]))
}

func (s *service) DeleteAllTokens(ctx context.Context, userID string) error {
	return s.repo.DeleteAll(ctx, userID)
}

var _ token.TokenService = (*service)(nil)
