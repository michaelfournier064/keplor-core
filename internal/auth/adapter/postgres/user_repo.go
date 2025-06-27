package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/auth/port"
	commonerrors "github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/google/uuid"
)

// userRepo implements auth.UserRepository using GORM.
type userRepo struct {
	db *gorm.DB
}

// NewAuthRepo returns a GORM-backed UserRepository.
func NewAuthRepo(db *gorm.DB) port.UserRepository {
	return &userRepo{db: db}
}

// UserRepository methods
func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	err := r.db.WithContext(ctx).Create(u).Error
	if err != nil {
		return commonerrors.NewHTTPError(500, "userRepo.Create error", err)
	}
	return nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	result := r.db.WithContext(ctx).Where("email = ?", email).First(u)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, commonerrors.NewHTTPError(404, "user not found", result.Error)
	}
	if result.Error != nil {
		return nil, commonerrors.NewHTTPError(500, "userRepo.FindByEmail error", result.Error)
	}
	return u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	u := &domain.User{}
	result := r.db.WithContext(ctx).Where("id = ?", id).First(u)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, commonerrors.NewHTTPError(404, "user not found", result.Error)
	}
	if result.Error != nil {
		return nil, commonerrors.NewHTTPError(500, "userRepo.FindByID error", result.Error)
	}
	return u, nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	updates := map[string]interface{}{
		"email":          u.Email,
		"username":       u.Username,
		"password":       u.Password,
		"updated_at":     u.UpdatedAt,
		"email_verified": u.EmailVerified,
	}
	err := r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", u.ID).Updates(updates).Error
	if err != nil {
		return commonerrors.NewHTTPError(500, "userRepo.Update error", err)
	}
	return nil
}

func (r *userRepo) Delete(ctx context.Context, u *domain.User) error {
	err := r.db.WithContext(ctx).Delete(&domain.User{}, "id = ?", u.ID).Error
	if err != nil {
		return commonerrors.NewHTTPError(500, "userRepo.Delete error", err)
	}
	return nil
}

func (r *userRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	u := &domain.User{}
	result := r.db.WithContext(ctx).Where("username = ?", username).First(u)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, commonerrors.NewHTTPError(404, "user not found", result.Error)
	}
	if result.Error != nil {
		return nil, commonerrors.NewHTTPError(500, "userRepo.FindByUsername error", result.Error)
	}
	return u, nil
}
