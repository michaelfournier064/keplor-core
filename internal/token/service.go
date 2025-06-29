package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"time"

	"github.com/KeplorStudios/keplor-core/common/errors"
	"github.com/KeplorStudios/keplor-core/common/utils"
)

// Token represents a token with metadata for validation and management.
type Token struct {
	ID        string    `gorm:"primaryKey"`
	UserID    string    `gorm:"not null"`
	Type      string    `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// TokenService defines token management operations.
type TokenService interface {
	GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error)
	ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error)
	DeleteToken(ctx context.Context, plainToken string) error
	DeleteAllTokens(ctx context.Context, userID string) error
}

// Service implements TokenService using a repository.
type Service struct {
	repo TokenRepository
}

// NewTokenService creates a new token service with the given repository.
func NewTokenService(repo TokenRepository) *Service {
	return &Service{repo: repo}
}

// generateToken creates a cryptographically secure random token.
func generateToken(r io.Reader) (string, string, error) {
	bytes := make([]byte, 32)
	if _, err := r.Read(bytes); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(bytes)
	hashedToken := hashToken(token)
	return token, hashedToken, nil
}

// hashToken creates a SHA-256 hash of the provided token.
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// GenerateToken creates a new token for the specified user and type.
func (s *Service) GenerateToken(ctx context.Context, userID, tokenType string, expiresIn time.Duration) (string, error) {
	plainToken, hashedToken, err := generateToken(rand.Reader)
	if err != nil {
		return "", errors.NewHTTPError(500, "failed to generate token", err)
	}

	expiresAt := utils.AddDuration(expiresIn)
	token := &Token{
		ID:        hashedToken,
		UserID:    userID,
		Type:      tokenType,
		ExpiresAt: expiresAt,
	}

	if err := s.repo.Save(ctx, token); err != nil {
		return "", errors.NewHTTPError(500, "failed to save token", err)
	}

	return plainToken, nil
}

// ValidateToken validates a token and returns its details if valid.
func (s *Service) ValidateToken(ctx context.Context, plainToken, tokenType string) (*Token, error) {
	hashedToken := hashToken(plainToken)

	token, err := s.repo.Find(ctx, hashedToken, tokenType)
	if err != nil {
		return nil, errors.NewHTTPError(401, "invalid or expired token", err)
	}

	if utils.IsAfterNow(token.ExpiresAt) {
		return nil, errors.NewHTTPError(401, "token expired", nil)
	}

	return token, nil
}

// DeleteToken removes a specific token from the database.
func (s *Service) DeleteToken(ctx context.Context, plainToken string) error {
	hashedToken := hashToken(plainToken)
	return s.repo.Delete(ctx, hashedToken)
}

// DeleteAllTokens removes all tokens for a specific user.
func (s *Service) DeleteAllTokens(ctx context.Context, userID string) error {
	return s.repo.DeleteAll(ctx, userID)
}
