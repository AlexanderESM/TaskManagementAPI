package tests

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestPostgresConstraintsAndReminderDedup(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("db.Ping: %v", err)
	}

	resetSchema(t, db)

	now := time.Now().UTC()
	userID := "user-1"
	projectID := "project-1"
	taskID := "task-1"

	mustExec(t, db, `INSERT INTO users (id, email, password_hash, name, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		userID, "test@example.com", "hash", "Test User", now, now)

	mustExec(t, db, `INSERT INTO projects (id, name, description, owner_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		projectID, "Demo", "Project", userID, now, now)

	mustExec(t, db, `INSERT INTO project_members (project_id, user_id, role, created_at) VALUES ($1, $2, $3, $4)`,
		projectID, userID, "owner", now)

	if _, err := db.Exec(`INSERT INTO project_members (project_id, user_id, role, created_at) VALUES ($1, $2, $3, $4)`,
		projectID, "user-2", "superadmin", now); err == nil {
		t.Fatal("expected invalid project role constraint violation")
	}

	if _, err := db.Exec(`INSERT INTO tasks (id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		"task-invalid-status", projectID, "Bad", "", "unknown", "medium", userID, userID, now, now, now); err == nil {
		t.Fatal("expected invalid task status constraint violation")
	}

	if _, err := db.Exec(`INSERT INTO tasks (id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		"task-invalid-priority", projectID, "Bad", "", "todo", "urgent", userID, userID, now, now, now); err == nil {
		t.Fatal("expected invalid task priority constraint violation")
	}

	mustExec(t, db, `INSERT INTO tasks (id, project_id, title, description, status, priority, assignee_id, created_by, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		taskID, projectID, "Good", "", "todo", "high", userID, userID, now.Add(2*time.Hour), now, now)

	remindDate := now.Truncate(24 * time.Hour)
	mustExec(t, db, `INSERT INTO notifications (id, user_id, task_id, type, title, message, is_read, remind_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		"notification-1", userID, taskID, "deadline_reminder", "Task deadline soon", "Good", false, remindDate, now)

	if _, err := db.Exec(`INSERT INTO notifications (id, user_id, task_id, type, title, message, is_read, remind_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		"notification-2", userID, taskID, "deadline_reminder", "Task deadline soon", "Good", false, remindDate, now); err == nil {
		t.Fatal("expected unique reminder dedup constraint violation")
	}
}

func resetSchema(t *testing.T, db *sql.DB) {
	t.Helper()

	down, err := os.ReadFile(filepath.Join("..", "migrations", "000001_init.down.sql"))
	if err != nil {
		t.Fatalf("read down migration: %v", err)
	}
	up, err := os.ReadFile(filepath.Join("..", "migrations", "000001_init.up.sql"))
	if err != nil {
		t.Fatalf("read up migration: %v", err)
	}

	execStatements(t, db, string(down))
	execStatements(t, db, string(up))
}

func execStatements(t *testing.T, db *sql.DB, sqlFile string) {
	t.Helper()
	for _, stmt := range strings.Split(sqlFile, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("exec statement failed: %v\nstatement: %s", err, stmt)
		}
	}
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
}
