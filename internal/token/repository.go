package token

import (
	"context"

	"gorm.io/gorm"
)

// TokenRepository defines token data access operations.
type TokenRepository interface {
	Delete(ctx context.Context, token string) error
	Find(ctx context.Context, token, tokenType string) (*Token, error)
	DeleteAll(ctx context.Context, userID string) error
	Save(ctx context.Context, token *Token) error
}

// NewTokenRepository creates a new token repository with the given database connection.
func NewTokenRepository(db *gorm.DB) TokenRepository {
	return &tokenRepository{db: db}
}

// tokenRepository implements TokenRepository using GORM.
type tokenRepository struct {
	db *gorm.DB
}

func (r *tokenRepository) Delete(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Where("id = ?", token).Delete(&Token{}).Error
}

func (r *tokenRepository) Find(ctx context.Context, token, tokenType string) (*Token, error) {
	var t Token
	err := r.db.WithContext(ctx).Where("id = ? AND token_type = ?", token, tokenType).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tokenRepository) DeleteAll(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&Token{}).Error
}

func (r *tokenRepository) Save(ctx context.Context, token *Token) error {
	return r.db.WithContext(ctx).Save(token).Error
}
