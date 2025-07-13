package email

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// OutboxEmail represents a queued e-mail waiting to be sent by a background worker.
// It follows the transactional outbox pattern so that e-mails are persisted in the
// same database used by the rest of the application.
//
// Status values:
//   pending   – never attempted.
//   retrying  – at least one attempt failed, next_try_at tells when to retry.
//   sent      – delivered successfully.
//   dead      – permanently failed after max retries.
//
// A partial index on (status, next_try_at) is recommended for efficient polling.
//
// NOTE: This table is managed via SQL migrations; it is *not* migrated by
// GORM AutoMigrate in production.
//
//   CREATE TYPE email_status AS ENUM ('pending','retrying','sent','dead');
//   CREATE TABLE emails_outbox (...);
//
// For local development you may still use AutoMigrate if desired.

type OutboxEmail struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	ToAddress  string    `gorm:"size:254;not null"`
	Subject    string    `gorm:"size:200;not null"`
	Body       string    `gorm:"type:text;not null"`
	Status     string    `gorm:"size:20;not null;default:'pending';index:idx_status_next_try_at,priority:1"`
	RetryCount int       `gorm:"not null;default:0"`
	LastError  string    `gorm:"type:text"`
	NextTryAt  time.Time `gorm:"index:idx_status_next_try_at,priority:2"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}

// OutboxRepository defines DB operations for queued e-mails.
// A simple implementation backed by GORM is provided below.
type OutboxRepository interface {
	Enqueue(ctx context.Context, email *OutboxEmail) error
	FetchBatchForSend(ctx context.Context, limit int) ([]OutboxEmail, error)
	MarkSent(ctx context.Context, id uint64) error
	MarkFailed(ctx context.Context, id uint64, nextTryAt time.Time, lastErr string, retryCount int) error
	// Delete removes an email from the outbox by ID.
	Delete(ctx context.Context, id uint64) error
}

type outboxRepo struct{ db *gorm.DB }

// NewOutboxRepository creates a new GORM-based repository.
func NewOutboxRepository(db *gorm.DB) OutboxRepository {
	return &outboxRepo{db: db}
}

func (r *outboxRepo) Enqueue(ctx context.Context, email *OutboxEmail) error {
	return r.db.WithContext(ctx).Create(email).Error
}

func (r *outboxRepo) FetchBatchForSend(ctx context.Context, limit int) ([]OutboxEmail, error) {
	var rows []OutboxEmail
	if err := r.db.WithContext(ctx).
		Where("status IN ? AND next_try_at <= ?", []string{"pending", "retrying"}, time.Now()).
		Order("created_at").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	// Mark them as retrying to avoid double send (optimistic; update in same tx)
	ids := make([]uint64, 0, len(rows))
	for _, e := range rows {
		ids = append(ids, e.ID)
	}
	if len(ids) > 0 {
		r.db.WithContext(ctx).Model(&OutboxEmail{}).
			Where("id IN ?", ids).
			Updates(map[string]interface{}{"status": "retrying", "updated_at": time.Now()})
	}
	return rows, nil
}

// Delete removes an email from the outbox by ID.
func (r *outboxRepo) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&OutboxEmail{}, id).Error
}

func (r *outboxRepo) MarkSent(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Model(&OutboxEmail{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": "sent", "updated_at": time.Now()}).Error
}

func (r *outboxRepo) MarkFailed(ctx context.Context, id uint64, nextTryAt time.Time, lastErr string, retryCount int) error {
	return r.db.WithContext(ctx).Model(&OutboxEmail{}).Where("id = ?", id).
		Updates(map[string]interface{}{"status": "retrying", "next_try_at": nextTryAt,
			"last_error": lastErr, "retry_count": retryCount, "updated_at": time.Now()}).Error
}
