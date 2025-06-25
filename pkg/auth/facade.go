// Package auth provides a simple facade over the internal authentication service.
package auth

import (
	"context"

	internal "github.com/KeplorStudios/keplor-core/internal/auth/app"
	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/auth/port"
)

// Service exposes the auth use cases.
type Service interface {
	Authenticate(ctx context.Context, email, password string) (User, error)
}

// NewService creates a new auth service.
func NewService(repo port.UserRepository) Service {
	return &service{inner: internal.NewService(repo, nil)}
}

type service struct{ inner *internal.Service }

func toUser(u *domain.User) User {
	return User{
		ID:            u.ID,
		Email:         u.Email,
		Username:      u.Username,
		Password:      u.Password,
		CreatedAtUnix: u.CreatedAt.Unix(),
		UpdatedAtUnix: u.UpdatedAt.Unix(),
		EmailVerified: u.EmailVerified,
	}
}

func (s *service) Authenticate(ctx context.Context, email, password string) (User, error) {
	du, err := s.inner.Authenticate(ctx, email, password)
	if du == nil {
		return User{}, err
	}
	return toUser(du), err
}
