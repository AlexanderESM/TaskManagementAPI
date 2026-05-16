package notification

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, userID, kind, title, message string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notifications (id, user_id, task_id, type, title, message, is_read, remind_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, uuid.NewString(), userID, nil, kind, title, message, false, nil, time.Now().UTC())
	return err
}

func (r *Repository) CreateDeadlineReminder(ctx context.Context, userID, taskID, title, message string, remindDate time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notifications (id, user_id, task_id, type, title, message, is_read, remind_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id, task_id, type, remind_date) DO NOTHING
	`, uuid.NewString(), userID, taskID, "deadline_reminder", title, message, false, remindDate.UTC().Truncate(24*time.Hour), time.Now().UTC())
	return err
}

func (r *Repository) List(ctx context.Context, userID string) ([]Notification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, type, title, message, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Notification
	for rows.Next() {
		var entity Notification
		if err := rows.Scan(&entity.ID, &entity.UserID, &entity.Type, &entity.Title, &entity.Message, &entity.IsRead, &entity.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, entity)
	}
	return items, rows.Err()
}

func (r *Repository) MarkRead(ctx context.Context, notificationID, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`, notificationID, userID)
	return err
}

func (r *Repository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notifications SET is_read = TRUE WHERE user_id = $1`, userID)
	return err
}
