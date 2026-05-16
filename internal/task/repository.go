package task

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

func (r *Repository) Create(ctx context.Context, projectID, createdBy string, input CreateTaskInput) (Task, error) {
	now := time.Now().UTC()
	entity := Task{
		ID:          uuid.NewString(),
		ProjectID:   projectID,
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		Priority:    input.Priority,
		AssigneeID:  input.AssigneeID,
		CreatedBy:   createdBy,
		DueDate:     input.DueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO tasks (id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, entity.ID, entity.ProjectID, entity.Title, entity.Description, entity.Status, entity.Priority, entity.AssigneeID, entity.CreatedBy, entity.DueDate, entity.CreatedAt, entity.UpdatedAt)
	return entity, err
}

func (r *Repository) GetByID(ctx context.Context, taskID, projectID string) (Task, error) {
	var entity Task
	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks WHERE id = $1 AND project_id = $2
	`, taskID, projectID).Scan(&entity.ID, &entity.ProjectID, &entity.Title, &entity.Description, &entity.Status, &entity.Priority, &entity.AssigneeID, &entity.CreatedBy, &entity.DueDate, &entity.CreatedAt, &entity.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, apperrors.New(404, "TASK_NOT_FOUND", "Task not found", nil)
	}
	return entity, err
}

func (r *Repository) List(ctx context.Context, projectID string, filter Filter) ([]Task, error) {
	query := `
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks
		WHERE project_id = $1
	`
	args := []any{projectID}
	idx := 2

	appendCond := func(cond string, value any) {
		query += fmt.Sprintf(" AND %s", fmt.Sprintf(cond, idx))
		args = append(args, value)
		idx++
	}

	if filter.Status != "" {
		appendCond("status = $%d", filter.Status)
	}
	if filter.Priority != "" {
		appendCond("priority = $%d", filter.Priority)
	}
	if filter.AssigneeID != "" {
		appendCond("assignee_id = $%d", filter.AssigneeID)
	}
	if filter.CreatedBy != "" {
		appendCond("created_by = $%d", filter.CreatedBy)
	}
	if filter.DueBefore != "" {
		appendCond("due_date <= $%d", filter.DueBefore)
	}
	if filter.DueAfter != "" {
		appendCond("due_date >= $%d", filter.DueAfter)
	}
	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", idx, idx+1)
		args = append(args, "%"+filter.Search+"%", "%"+filter.Search+"%")
		idx += 2
	}

	sort := "created_at DESC"
	switch strings.ToLower(filter.Sort) {
	case "due_date":
		sort = "due_date ASC NULLS LAST"
	case "priority":
		sort = "priority DESC"
	case "updated_at":
		sort = "updated_at DESC"
	}
	query += " ORDER BY " + sort

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Task
	for rows.Next() {
		var entity Task
		if err := rows.Scan(&entity.ID, &entity.ProjectID, &entity.Title, &entity.Description, &entity.Status, &entity.Priority, &entity.AssigneeID, &entity.CreatedBy, &entity.DueDate, &entity.CreatedAt, &entity.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, entity)
	}

	return items, rows.Err()
}

func (r *Repository) Update(ctx context.Context, taskID, projectID string, input UpdateTaskInput) (Task, error) {
	entity, err := r.GetByID(ctx, taskID, projectID)
	if err != nil {
		return Task{}, err
	}
	if input.Title != nil {
		entity.Title = *input.Title
	}
	if input.Description != nil {
		entity.Description = *input.Description
	}
	if input.Status != nil {
		entity.Status = *input.Status
	}
	if input.Priority != nil {
		entity.Priority = *input.Priority
	}
	if input.AssigneeID != nil {
		entity.AssigneeID = input.AssigneeID
	}
	if input.DueDate != nil {
		entity.DueDate = input.DueDate
	}
	entity.UpdatedAt = time.Now().UTC()

	_, err = r.db.ExecContext(ctx, `
		UPDATE tasks
		SET title = $2, description = $3, status = $4, priority = $5, assignee_id = $6, due_date = $7, updated_at = $8
		WHERE id = $1 AND project_id = $9
	`, taskID, entity.Title, entity.Description, entity.Status, entity.Priority, entity.AssigneeID, entity.DueDate, entity.UpdatedAt, projectID)
	return entity, err
}

func (r *Repository) Delete(ctx context.Context, taskID, projectID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1 AND project_id = $2`, taskID, projectID)
	return err
}

func (r *Repository) DueSoon(ctx context.Context, before time.Time) ([]Task, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks
		WHERE due_date IS NOT NULL AND due_date <= $1 AND status NOT IN ('done', 'archived')
	`, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var entity Task
		if err := rows.Scan(&entity.ID, &entity.ProjectID, &entity.Title, &entity.Description, &entity.Status, &entity.Priority, &entity.AssigneeID, &entity.CreatedBy, &entity.DueDate, &entity.CreatedAt, &entity.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, entity)
	}
	return tasks, rows.Err()
}
