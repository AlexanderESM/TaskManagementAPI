package tests

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"taskmanagementapi/internal/auth"
	"taskmanagementapi/internal/comment"
	"taskmanagementapi/internal/notification"
	"taskmanagementapi/internal/project"
	"taskmanagementapi/internal/task"
	"taskmanagementapi/internal/worker"
)

func TestCrossProjectTaskAccessUsesProjectScopedQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := task.NewRepository(db)
	rows := sqlmock.NewRows([]string{
		"id", "project_id", "title", "description", "status", "priority", "assignee_id", "created_by", "due_date", "created_at", "updated_at",
	}).AddRow("task-1", "project-1", "Title", "Desc", "todo", "medium", nil, "user-1", nil, time.Now(), time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks WHERE id = $1 AND project_id = $2
	`)).
		WithArgs("task-1", "project-1").
		WillReturnRows(rows)

	if _, err := repo.GetByID(context.Background(), "task-1", "project-1"); err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestCrossProjectCommentMutationUsesProjectAndTaskScopedQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := comment.NewRepository(db)
	rows := sqlmock.NewRows([]string{
		"id", "task_id", "author_id", "content", "created_at", "updated_at",
	}).AddRow("comment-1", "task-1", "user-1", "hello", time.Now(), time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT c.id, c.task_id, c.author_id, c.content, c.created_at, c.updated_at
		FROM comments c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.id = $1 AND c.task_id = $2 AND t.project_id = $3
	`)).
		WithArgs("comment-1", "task-1", "project-1").
		WillReturnRows(rows)

	if _, err := repo.GetByID(context.Background(), "comment-1", "task-1", "project-1"); err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestTaskRepositoryUpdateUsesProjectScopedQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := task.NewRepository(db)
	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{
		"id", "project_id", "title", "description", "status", "priority", "assignee_id", "created_by", "due_date", "created_at", "updated_at",
	}).AddRow("task-1", "project-1", "Old", "Desc", "todo", "medium", nil, "user-1", nil, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks WHERE id = $1 AND project_id = $2
	`)).
		WithArgs("task-1", "project-1").
		WillReturnRows(rows)

	title := "New"
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE tasks
		SET title = $2, description = $3, status = $4, priority = $5, assignee_id = $6, due_date = $7, updated_at = $8
		WHERE id = $1 AND project_id = $9
	`)).
		WithArgs("task-1", "New", "Desc", "todo", "medium", nil, nil, sqlmock.AnyArg(), "project-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := repo.Update(context.Background(), "task-1", "project-1", task.UpdateTaskInput{Title: &title}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestCommentRepositoryUpdateUsesTaskAndProjectScopedQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := comment.NewRepository(db)
	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{
		"id", "task_id", "author_id", "content", "created_at", "updated_at",
	}).AddRow("comment-1", "task-1", "user-1", "old", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT c.id, c.task_id, c.author_id, c.content, c.created_at, c.updated_at
		FROM comments c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.id = $1 AND c.task_id = $2 AND t.project_id = $3
	`)).
		WithArgs("comment-1", "task-1", "project-1").
		WillReturnRows(rows)

	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE comments
		SET content = $4, updated_at = $5
		WHERE id = $1
		  AND task_id = $2
		  AND task_id IN (SELECT id FROM tasks WHERE project_id = $3)
	`)).
		WithArgs("comment-1", "task-1", "project-1", "new", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := repo.Update(context.Background(), "comment-1", "task-1", "project-1", "new"); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestRoleEscalationThroughOwnerIsRejected(t *testing.T) {
	service := project.NewService(nil)
	err := service.AddMember(context.Background(), "project-1", "user-1", project.AddMemberInput{
		UserID: "target-1",
		Role:   project.RoleOwner,
	})
	if err == nil || !strings.Contains(err.Error(), "Owner role cannot be assigned") {
		t.Fatalf("expected owner assignment to be rejected, got %v", err)
	}
}

func TestInvalidRoleStringIsRejected(t *testing.T) {
	service := project.NewService(nil)
	err := service.AddMember(context.Background(), "project-1", "user-1", project.AddMemberInput{
		UserID: "target-1",
		Role:   "superadmin",
	})
	if err == nil || !strings.Contains(err.Error(), "Role must be one of") {
		t.Fatalf("expected invalid role to be rejected, got %v", err)
	}
}

func TestTaskServiceCrossProjectAccessReturnsNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	projectRepo := project.NewRepository(db)
	projectService := project.NewService(projectRepo)
	taskRepo := task.NewRepository(db)
	service := task.NewService(taskRepo, projectService, (*redis.Client)(nil), nil)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2
	`)).
		WithArgs("project-a", "user-1").
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(project.RoleMember))

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks WHERE id = $1 AND project_id = $2
	`)).
		WithArgs("task-from-project-b", "project-a").
		WillReturnError(sql.ErrNoRows)

	_, err = service.Get(context.Background(), "project-a", "task-from-project-b", "user-1")
	if err == nil || !strings.Contains(err.Error(), "Task not found") {
		t.Fatalf("expected scoped task lookup to fail, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestCommentServiceCrossProjectMutationReturnsNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	projectRepo := project.NewRepository(db)
	projectService := project.NewService(projectRepo)
	taskRepo := task.NewRepository(db)
	commentRepo := comment.NewRepository(db)
	service := comment.NewService(commentRepo, projectService, taskRepo, nil)

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2
	`)).
		WithArgs("project-a", "user-1").
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(project.RoleMember))

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT c.id, c.task_id, c.author_id, c.content, c.created_at, c.updated_at
		FROM comments c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.id = $1 AND c.task_id = $2 AND t.project_id = $3
	`)).
		WithArgs("comment-from-project-b", "task-from-project-b", "project-a").
		WillReturnError(sql.ErrNoRows)

	_, err = service.Update(context.Background(), "project-a", "task-from-project-b", "comment-from-project-b", "user-1", comment.UpdateCommentInput{Content: "x"})
	if err == nil || !strings.Contains(err.Error(), "Comment not found") {
		t.Fatalf("expected scoped comment lookup to fail, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestDuplicateDeadlineRemindersUseConflictDoNothing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := notification.NewRepository(db)
	mock.ExpectExec(regexp.MustCompile(`INSERT INTO notifications[\s\S]*ON CONFLICT \(user_id, task_id, type, remind_date\) DO NOTHING`).String()).
		WithArgs(sqlmock.AnyArg(), "user-1", "task-1", "deadline_reminder", "Task deadline soon", "Title", false, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.CreateDeadlineReminder(context.Background(), "user-1", "task-1", "Task deadline soon", "Title", time.Now().UTC()); err != nil {
		t.Fatalf("CreateDeadlineReminder: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestDeadlineWorkerRetriesSameReminderWithDeduplicatingInsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	now := time.Now().UTC().Add(2 * time.Hour)
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{
			"id", "project_id", "title", "description", "status", "priority", "assignee_id", "created_by", "due_date", "created_at", "updated_at",
		}).AddRow("task-1", "project-1", "Title", "Desc", "in_progress", "high", "user-1", "creator-1", now, now, now)
	}

	query := regexp.QuoteMeta(`
		SELECT id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at
		FROM tasks
		WHERE due_date IS NOT NULL AND due_date <= $1 AND status NOT IN ('done', 'archived')
	`)
	insert := regexp.MustCompile(`INSERT INTO notifications[\s\S]*ON CONFLICT \(user_id, task_id, type, remind_date\) DO NOTHING`).String()

	mock.ExpectQuery(query).WithArgs(sqlmock.AnyArg()).WillReturnRows(rows())
	mock.ExpectExec(insert).
		WithArgs(sqlmock.AnyArg(), "user-1", "task-1", "deadline_reminder", "Task deadline soon", "Title", false, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(query).WithArgs(sqlmock.AnyArg()).WillReturnRows(rows())
	mock.ExpectExec(insert).
		WithArgs(sqlmock.AnyArg(), "user-1", "task-1", "deadline_reminder", "Task deadline soon", "Title", false, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 0))

	w := worker.NewDeadlineWorker(db, 10*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	w.Start(ctx, &wg, slog.Default())
	time.Sleep(30 * time.Millisecond)
	cancel()
	wg.Wait()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("ExpectationsWereMet: %v", err)
	}
}

func TestBindingErrorReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := auth.NewHandler(nil)
	router.POST("/auth/register", handler.Register)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Fatalf("expected bind error body, got %s", w.Body.String())
	}
}
