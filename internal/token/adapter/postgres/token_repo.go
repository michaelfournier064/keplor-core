package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	commonerrors "github.com/KeplorStudios/keplor-core/internal/common/errors"

	port "github.com/KeplorStudios/keplor-core/internal/token/port"
)

// gormRepo implements port.Repository using GORM.
type gormRepo struct {
	db *gorm.DB
}

// NewGormRepository returns a GORM-backed Repository.
func NewGormRepository(db *gorm.DB) port.Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) Save(ctx context.Context, t *port.Token) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *gormRepo) Find(ctx context.Context, tok, tokenType string) (*port.Token, error) {
	m := &port.Token{}
	result := r.db.WithContext(ctx).Where("token = ? AND type = ?", tok, tokenType).First(m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, commonerrors.NewHTTPError(404, "token not found", result.Error)
	}
	return m, result.Error
}

func (r *gormRepo) Delete(ctx context.Context, tok string) error {
	return r.db.WithContext(ctx).Where("token = ?", tok).Delete(&port.Token{}).Error
}

func (r *gormRepo) DeleteAll(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&port.Token{}).Error
}
