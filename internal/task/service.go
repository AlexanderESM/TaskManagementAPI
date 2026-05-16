package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"taskmanagementapi/internal/project"
	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/validator"

	"github.com/redis/go-redis/v9"
)

type notifier interface {
	Create(ctx context.Context, userID, kind, title, message string) error
}

type Service struct {
	repo          *Repository
	projects      *project.Service
	redis         *redis.Client
	notifications notifier
}

func NewService(repo *Repository, projects *project.Service, redis *redis.Client, notifications notifier) *Service {
	return &Service{repo: repo, projects: projects, redis: redis, notifications: notifications}
}

func (s *Service) Create(ctx context.Context, projectID, actorID string, input CreateTaskInput) (Task, error) {
	if err := validator.Required(input.Title, "title"); err != nil {
		return Task{}, err
	}
	role, err := s.projects.CheckRole(ctx, projectID, actorID)
	if err != nil {
		return Task{}, err
	}
	if role == project.RoleViewer {
		return Task{}, apperrors.New(403, "VIEWER_CANNOT_CREATE_TASK", "Viewer cannot create tasks", nil)
	}
	if input.Status == "" {
		input.Status = StatusTodo
	}
	if !IsValidStatus(input.Status) {
		return Task{}, apperrors.New(400, "INVALID_TASK_STATUS", "Status must be one of: todo, in_progress, review, done, archived", nil)
	}
	if input.Priority == "" {
		input.Priority = PriorityMedium
	}
	if !IsValidPriority(input.Priority) {
		return Task{}, apperrors.New(400, "INVALID_TASK_PRIORITY", "Priority must be one of: low, medium, high, critical", nil)
	}
	if input.AssigneeID != nil {
		if _, err := s.projects.CheckRole(ctx, projectID, *input.AssigneeID); err != nil {
			return Task{}, apperrors.New(400, "ASSIGNEE_NOT_IN_PROJECT", "Assignee must be a project member", nil)
		}
	}

	entity, err := s.repo.Create(ctx, projectID, actorID, input)
	if err != nil {
		return Task{}, err
	}
	s.invalidateCache(ctx, projectID)

	if entity.AssigneeID != nil {
		_ = s.notifications.Create(ctx, *entity.AssigneeID, "task_assigned", "New task assigned", entity.Title)
	}
	return entity, nil
}

func (s *Service) List(ctx context.Context, projectID, actorID string, filter Filter) ([]Task, error) {
	if _, err := s.projects.CheckRole(ctx, projectID, actorID); err != nil {
		return nil, err
	}
	if filter.Status != "" && !IsValidStatus(filter.Status) {
		return nil, apperrors.New(400, "INVALID_TASK_STATUS", "Status must be one of: todo, in_progress, review, done, archived", nil)
	}
	if filter.Priority != "" && !IsValidPriority(filter.Priority) {
		return nil, apperrors.New(400, "INVALID_TASK_PRIORITY", "Priority must be one of: low, medium, high, critical", nil)
	}

	cacheKey := s.cacheKey(projectID, filter)
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var items []Task
		if json.Unmarshal([]byte(cached), &items) == nil {
			return items, nil
		}
	}

	items, err := s.repo.List(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	if payload, err := json.Marshal(items); err == nil {
		_ = s.redis.Set(ctx, cacheKey, payload, 2*time.Minute).Err()
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, projectID, taskID, actorID string) (Task, error) {
	if _, err := s.projects.CheckRole(ctx, projectID, actorID); err != nil {
		return Task{}, err
	}
	return s.repo.GetByID(ctx, taskID, projectID)
}

func (s *Service) Update(ctx context.Context, projectID, taskID, actorID string, input UpdateTaskInput) (Task, error) {
	role, err := s.projects.CheckRole(ctx, projectID, actorID)
	if err != nil {
		return Task{}, err
	}
	current, err := s.repo.GetByID(ctx, taskID, projectID)
	if err != nil {
		return Task{}, err
	}
	if role == project.RoleViewer {
		return Task{}, apperrors.ErrForbidden
	}
	if role == project.RoleMember && current.CreatedBy != actorID {
		return Task{}, apperrors.New(403, "MEMBER_CAN_EDIT_ONLY_OWN_TASKS", "Member can edit only own tasks", nil)
	}
	if input.Status != nil && !IsValidStatus(*input.Status) {
		return Task{}, apperrors.New(400, "INVALID_TASK_STATUS", "Status must be one of: todo, in_progress, review, done, archived", nil)
	}
	if input.Priority != nil && !IsValidPriority(*input.Priority) {
		return Task{}, apperrors.New(400, "INVALID_TASK_PRIORITY", "Priority must be one of: low, medium, high, critical", nil)
	}
	if input.AssigneeID != nil && *input.AssigneeID != "" {
		if _, err := s.projects.CheckRole(ctx, projectID, *input.AssigneeID); err != nil {
			return Task{}, apperrors.New(400, "ASSIGNEE_NOT_IN_PROJECT", "Assignee must be a project member", nil)
		}
	}

	updated, err := s.repo.Update(ctx, taskID, projectID, input)
	if err != nil {
		return Task{}, err
	}
	s.invalidateCache(ctx, projectID)

	if input.Status != nil && current.AssigneeID != nil {
		_ = s.notifications.Create(ctx, *current.AssigneeID, "task_status_changed", "Task status updated", updated.Title+": "+updated.Status)
	}
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, projectID, taskID, actorID string) error {
	role, err := s.projects.CheckRole(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	entity, err := s.repo.GetByID(ctx, taskID, projectID)
	if err != nil {
		return err
	}
	if role == project.RoleViewer {
		return apperrors.ErrForbidden
	}
	if role == project.RoleMember && entity.CreatedBy != actorID {
		return apperrors.New(403, "MEMBER_CAN_DELETE_ONLY_OWN_TASKS", "Member can delete only own tasks", nil)
	}
	s.invalidateCache(ctx, projectID)
	return s.repo.Delete(ctx, taskID, projectID)
}

func (s *Service) cacheKey(projectID string, filter Filter) string {
	return fmt.Sprintf("tasks:project:%s:status:%s:priority:%s:assignee:%s:created_by:%s:search:%s:page:%d:limit:%d:sort:%s",
		projectID, filter.Status, filter.Priority, filter.AssigneeID, filter.CreatedBy, filter.Search, filter.Page, filter.Limit, filter.Sort)
}

func (s *Service) invalidateCache(ctx context.Context, projectID string) {
	iter := s.redis.Scan(ctx, 0, "tasks:project:"+projectID+":*", 0).Iterator()
	for iter.Next(ctx) {
		_ = s.redis.Del(ctx, iter.Val()).Err()
	}
}
