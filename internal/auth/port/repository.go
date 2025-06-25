package port

import (
    "context"

    "github.com/KeplorStudios/keplor-core/internal/auth/domain"
    "github.com/google/uuid"
)

// UserRepository provides CRUD operations for user accounts.
type UserRepository interface {
    Create(ctx context.Context, u *domain.User) error
    FindByEmail(ctx context.Context, email string) (*domain.User, error)
    FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
    Update(ctx context.Context, u *domain.User) error
    Delete(ctx context.Context, u *domain.User) error
    FindByUsername(ctx context.Context, username string) (*domain.User, error)
}
