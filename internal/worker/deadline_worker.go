package worker

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"taskmanagementapi/internal/notification"
	"taskmanagementapi/internal/task"
	"time"
)

type DeadlineWorker struct {
	tasks         *task.Repository
	notifications *notification.Repository
	interval      time.Duration
}

func NewDeadlineWorker(db *sql.DB, interval time.Duration) *DeadlineWorker {
	return &DeadlineWorker{
		tasks:         task.NewRepository(db),
		notifications: notification.NewRepository(db),
		interval:      interval,
	}
}

func (w *DeadlineWorker) Start(ctx context.Context, wg *sync.WaitGroup, log *slog.Logger) {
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
				items, err := w.tasks.DueSoon(ctx, time.Now().UTC().Add(24*time.Hour))
				if err != nil {
					log.Error("deadline worker failed", "error", err)
					continue
				}
				for _, item := range items {
					if item.AssigneeID == nil || item.DueDate == nil {
						continue
					}
					if err := w.notifications.CreateDeadlineReminder(ctx, *item.AssigneeID, item.ID, "Task deadline soon", item.Title, *item.DueDate); err != nil {
						log.Error("deadline reminder failed", "task_id", item.ID, "error", err)
					}
				}
			}
		}
	}()
}
