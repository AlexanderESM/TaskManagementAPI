package comment

import (
	"context"

	"taskmanagementapi/internal/project"
	"taskmanagementapi/internal/task"
	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/validator"
)

type notifier interface {
	Create(ctx context.Context, userID, kind, title, message string) error
}

type Service struct {
	repo          *Repository
	projects      *project.Service
	tasks         *task.Repository
	notifications notifier
}

func NewService(repo *Repository, projects *project.Service, tasks *task.Repository, notifications notifier) *Service {
	return &Service{repo: repo, projects: projects, tasks: tasks, notifications: notifications}
}

func (s *Service) Create(ctx context.Context, projectID, taskID, actorID string, input CreateCommentInput) (Comment, error) {
	if err := validator.Required(input.Content, "content"); err != nil {
		return Comment{}, err
	}
	role, err := s.projects.CheckRole(ctx, projectID, actorID)
	if err != nil {
		return Comment{}, err
	}
	if role == project.RoleViewer {
		return Comment{}, apperrors.New(403, "VIEWER_CANNOT_COMMENT", "Viewer can only read comments", nil)
	}
	taskEntity, err := s.tasks.GetByID(ctx, taskID, projectID)
	if err != nil {
		return Comment{}, err
	}
	entity, err := s.repo.Create(ctx, taskID, actorID, input.Content)
	if err == nil && taskEntity.AssigneeID != nil {
		_ = s.notifications.Create(ctx, *taskEntity.AssigneeID, "task_commented", "New task comment", input.Content)
	}
	return entity, err
}

func (s *Service) List(ctx context.Context, projectID, taskID, actorID string) ([]Comment, error) {
	if _, err := s.projects.CheckRole(ctx, projectID, actorID); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, taskID, projectID)
}

func (s *Service) Update(ctx context.Context, projectID, taskID, commentID, actorID string, input UpdateCommentInput) (Comment, error) {
	if err := validator.Required(input.Content, "content"); err != nil {
		return Comment{}, err
	}
	if _, err := s.projects.CheckRole(ctx, projectID, actorID); err != nil {
		return Comment{}, err
	}
	entity, err := s.repo.GetByID(ctx, commentID, taskID, projectID)
	if err != nil {
		return Comment{}, err
	}
	if entity.AuthorID != actorID {
		return Comment{}, apperrors.New(403, "ONLY_AUTHOR_CAN_EDIT_COMMENT", "Only author can edit comment", nil)
	}
	return s.repo.Update(ctx, commentID, taskID, projectID, input.Content)
}

func (s *Service) Delete(ctx context.Context, projectID, taskID, commentID, actorID string) error {
	role, err := s.projects.CheckRole(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	entity, err := s.repo.GetByID(ctx, commentID, taskID, projectID)
	if err != nil {
		return err
	}
	if entity.AuthorID != actorID && role != project.RoleAdmin && role != project.RoleOwner {
		return apperrors.New(403, "COMMENT_DELETE_FORBIDDEN", "You cannot delete this comment", nil)
	}
	return s.repo.Delete(ctx, commentID, taskID, projectID)
}
