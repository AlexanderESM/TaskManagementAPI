package worker

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"time"
)

type TokenCleanupWorker struct {
	db       *sql.DB
	interval time.Duration
}

func NewTokenCleanupWorker(db *sql.DB, interval time.Duration) *TokenCleanupWorker {
	return &TokenCleanupWorker{db: db, interval: interval}
}

func (w *TokenCleanupWorker) Start(ctx context.Context, wg *sync.WaitGroup, log *slog.Logger) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, err := w.db.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE expires_at <= NOW()`); err != nil {
					log.Error("token cleanup worker failed", "error", err)
				}
			}
		}
	}()
}
