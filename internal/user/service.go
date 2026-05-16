package user

import (
	"context"

	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/validator"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetMe(ctx context.Context, userID string) (User, error) {
	return s.repo.GetByID(ctx, userID)
}

func (s *Service) UpdateMe(ctx context.Context, userID string, input UpdateProfileInput) (User, error) {
	if input.Name != nil {
		if err := validator.Required(*input.Name, "name"); err != nil {
			return User{}, err
		}
	}
	if input.Email != nil {
		if err := validator.Required(*input.Email, "email"); err != nil {
			return User{}, err
		}
	}
	return s.repo.UpdateProfile(ctx, userID, input)
}

func (s *Service) ChangePassword(ctx context.Context, userID string, input ChangePasswordInput) error {
	if err := validator.Required(input.CurrentPassword, "current_password"); err != nil {
		return err
	}
	if err := validator.Required(input.NewPassword, "new_password"); err != nil {
		return err
	}

	u, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(input.CurrentPassword)); err != nil {
		return apperrors.New(400, "INVALID_PASSWORD", "Current password is incorrect", nil)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(ctx, userID, string(hash))
}
