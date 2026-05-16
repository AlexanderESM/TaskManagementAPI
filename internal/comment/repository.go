package comment

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperrors "taskmanagementapi/pkg/errors"

	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, taskID, authorID, content string) (Comment, error) {
	now := time.Now().UTC()
	entity := Comment{
		ID:        uuid.NewString(),
		TaskID:    taskID,
		AuthorID:  authorID,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO comments (id, task_id, author_id, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, entity.ID, entity.TaskID, entity.AuthorID, entity.Content, entity.CreatedAt, entity.UpdatedAt)
	return entity, err
}

func (r *Repository) List(ctx context.Context, taskID, projectID string) ([]Comment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.task_id, c.author_id, c.content, c.created_at, c.updated_at
		FROM comments c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.task_id = $1 AND t.project_id = $2
		ORDER BY c.created_at ASC
	`, taskID, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Comment
	for rows.Next() {
		var entity Comment
		if err := rows.Scan(&entity.ID, &entity.TaskID, &entity.AuthorID, &entity.Content, &entity.CreatedAt, &entity.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, entity)
	}
	return items, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, commentID, taskID, projectID string) (Comment, error) {
	var entity Comment
	err := r.db.QueryRowContext(ctx, `
		SELECT c.id, c.task_id, c.author_id, c.content, c.created_at, c.updated_at
		FROM comments c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.id = $1 AND c.task_id = $2 AND t.project_id = $3
	`, commentID, taskID, projectID).Scan(&entity.ID, &entity.TaskID, &entity.AuthorID, &entity.Content, &entity.CreatedAt, &entity.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, apperrors.New(404, "COMMENT_NOT_FOUND", "Comment not found", nil)
	}
	return entity, err
}

func (r *Repository) Update(ctx context.Context, commentID, taskID, projectID, content string) (Comment, error) {
	entity, err := r.GetByID(ctx, commentID, taskID, projectID)
	if err != nil {
		return Comment{}, err
	}
	entity.Content = content
	entity.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `
		UPDATE comments
		SET content = $4, updated_at = $5
		WHERE id = $1
		  AND task_id = $2
		  AND task_id IN (SELECT id FROM tasks WHERE project_id = $3)
	`, commentID, taskID, projectID, entity.Content, entity.UpdatedAt)
	return entity, err
}

func (r *Repository) Delete(ctx context.Context, commentID, taskID, projectID string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM comments
		WHERE id = $1 AND task_id = $2 AND task_id IN (SELECT id FROM tasks WHERE project_id = $3)
	`, commentID, taskID, projectID)
	return err
}
