package project

import (
	"context"
	"strings"

	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/validator"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, ownerID string, input CreateProjectInput) (Project, error) {
	if err := validator.Required(input.Name, "name"); err != nil {
		return Project{}, err
	}
	return s.repo.Create(ctx, ownerID, input)
}

func (s *Service) List(ctx context.Context, userID string) ([]Project, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) Get(ctx context.Context, projectID, userID string) (Project, error) {
	if _, err := s.repo.GetRole(ctx, projectID, userID); err != nil {
		return Project{}, err
	}
	return s.repo.GetByID(ctx, projectID)
}

func (s *Service) Update(ctx context.Context, projectID, userID string, input UpdateProjectInput) (Project, error) {
	role, err := s.repo.GetRole(ctx, projectID, userID)
	if err != nil {
		return Project{}, err
	}
	if role == RoleViewer {
		return Project{}, apperrors.ErrForbidden
	}
	return s.repo.Update(ctx, projectID, input)
}

func (s *Service) Delete(ctx context.Context, projectID, userID string) error {
	role, err := s.repo.GetRole(ctx, projectID, userID)
	if err != nil {
		return err
	}
	if role != RoleOwner {
		return apperrors.New(403, "ONLY_OWNER_CAN_DELETE_PROJECT", "Only owner can delete project", nil)
	}
	return s.repo.Delete(ctx, projectID)
}

func (s *Service) AddMember(ctx context.Context, projectID, actorID string, input AddMemberInput) error {
	if err := validator.Required(input.UserID, "user_id"); err != nil {
		return err
	}
	if err := validator.Required(input.Role, "role"); err != nil {
		return err
	}
	input.Role = strings.ToLower(strings.TrimSpace(input.Role))
	if input.Role == RoleOwner {
		return apperrors.New(400, "OWNER_ROLE_NOT_ASSIGNABLE", "Owner role cannot be assigned through members endpoint", nil)
	}
	if input.Role != RoleAdmin && input.Role != RoleMember && input.Role != RoleViewer {
		return apperrors.New(400, "INVALID_PROJECT_ROLE", "Role must be one of: admin, member, viewer", nil)
	}
	role, err := s.repo.GetRole(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	if role != RoleOwner && role != RoleAdmin {
		return apperrors.ErrForbidden
	}
	return s.repo.AddMember(ctx, projectID, input)
}

func (s *Service) ListMembers(ctx context.Context, projectID, actorID string) ([]Member, error) {
	if _, err := s.repo.GetRole(ctx, projectID, actorID); err != nil {
		return nil, err
	}
	return s.repo.ListMembers(ctx, projectID)
}

func (s *Service) RemoveMember(ctx context.Context, projectID, actorID, targetUserID string) error {
	role, err := s.repo.GetRole(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	targetRole, err := s.repo.GetRole(ctx, projectID, targetUserID)
	if err != nil {
		return err
	}
	if role != RoleOwner && role != RoleAdmin {
		return apperrors.ErrForbidden
	}
	if targetRole == RoleOwner {
		return apperrors.New(403, "OWNER_CANNOT_BE_REMOVED", "Owner cannot be removed from project", nil)
	}
	return s.repo.RemoveMember(ctx, projectID, targetUserID)
}

func (s *Service) CheckRole(ctx context.Context, projectID, userID string) (string, error) {
	return s.repo.GetRole(ctx, projectID, userID)
}
