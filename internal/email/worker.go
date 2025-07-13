package email

import (
	"context"
	"time"

	"github.com/KeplorStudios/keplor-core/common/logger"
)

const (
	workerBatchSize      = 50
	workerMaxRetries     = 5
	workerBaseRetryDelay = time.Minute
	workerPollInterval   = 10 * time.Second
)

// StartOutboxWorker launches a background goroutine that periodically polls
// the emails_outbox table and attempts to deliver pending e-mails via the
// provided EmailSender. It stops when ctx is cancelled.
func StartOutboxWorker(ctx context.Context, repo OutboxRepository, sender EmailSender, log logger.Logger) {
	go func() {
		ticker := time.NewTicker(workerPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				processBatch(ctx, repo, sender, log)
			}
		}
	}()
}

func processBatch(ctx context.Context, repo OutboxRepository, sender EmailSender, log logger.Logger) {
	rows, err := repo.FetchBatchForSend(ctx, workerBatchSize)
	if err != nil {
		log.Error("worker: fetch batch failed", "error", err)
		return
	}
	for _, row := range rows {
		if err := sender.SendEmail(row.ToAddress, row.Subject, row.Body); err != nil {
			next := time.Now().Add(workerBaseRetryDelay * time.Duration(row.RetryCount+1))
			retry := row.RetryCount + 1
			_ = repo.MarkFailed(ctx, row.ID, next, err.Error(), retry)
			if retry >= workerMaxRetries {
				_ = repo.MarkFailed(ctx, row.ID, next, "reached max retries", retry)
			}
			log.Error("worker: send email failed", "id", row.ID, "error", err)
			continue
		}
		if err := repo.MarkSent(ctx, row.ID); err != nil {
			log.Error("worker: mark sent error", "error", err)
			continue
		}
		// Delete email from outbox after successful send
		if err := repo.Delete(ctx, row.ID); err != nil {
			log.Error("worker: delete sent email error", "error", err)
		}
	}
}
