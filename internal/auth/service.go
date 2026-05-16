package auth

import (
	"context"
	"time"

	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/validator"

	"taskmanagementapi/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	users  *user.Repository
	repo   *Repository
	tokens *TokenManager
}

func NewService(users *user.Repository, repo *Repository, tokens *TokenManager) *Service {
	return &Service{users: users, repo: repo, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (user.User, TokenPair, error) {
	if err := validator.Required(input.Email, "email"); err != nil {
		return user.User{}, TokenPair{}, err
	}
	if err := validator.Required(input.Name, "name"); err != nil {
		return user.User{}, TokenPair{}, err
	}
	if err := validator.Required(input.Password, "password"); err != nil {
		return user.User{}, TokenPair{}, err
	}

	existingUser, err := s.users.GetByEmail(ctx, input.Email)
	if err == nil && existingUser.ID != "" {
		return user.User{}, TokenPair{}, apperrors.New(409, "EMAIL_ALREADY_EXISTS", "Email already exists", nil)
	}
	if err != nil && err != apperrors.ErrUserNotFound {
		return user.User{}, TokenPair{}, apperrors.New(503, "USER_LOOKUP_FAILED", "Could not verify email uniqueness", nil)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, TokenPair{}, err
	}

	createdUser, err := s.users.Create(ctx, input.Email, input.Name, string(hash))
	if err != nil {
		return user.User{}, TokenPair{}, err
	}

	pair, err := s.issueTokens(ctx, createdUser.ID)
	return createdUser, pair, err
}

func (s *Service) Login(ctx context.Context, input LoginInput) (user.User, TokenPair, error) {
	if err := validator.Required(input.Email, "email"); err != nil {
		return user.User{}, TokenPair{}, err
	}
	if err := validator.Required(input.Password, "password"); err != nil {
		return user.User{}, TokenPair{}, err
	}

	u, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil {
		return user.User{}, TokenPair{}, apperrors.New(401, "INVALID_CREDENTIALS", "Invalid credentials", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(input.Password)); err != nil {
		return user.User{}, TokenPair{}, apperrors.New(401, "INVALID_CREDENTIALS", "Invalid credentials", nil)
	}

	pair, err := s.issueTokens(ctx, u.ID)
	return u, pair, err
}

func (s *Service) Refresh(ctx context.Context, input RefreshInput) (TokenPair, error) {
	userID, err := s.tokens.ParseRefreshToken(input.RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	record, err := s.repo.GetRefreshToken(ctx, input.RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	if record.UserID != userID || time.Now().UTC().After(record.ExpiresAt) {
		return TokenPair{}, apperrors.ErrUnauthorized
	}

	if err := s.repo.DeleteRefreshToken(ctx, input.RefreshToken); err != nil {
		return TokenPair{}, err
	}

	return s.issueTokens(ctx, userID)
}

func (s *Service) Logout(ctx context.Context, input RefreshInput) error {
	if err := validator.Required(input.RefreshToken, "refresh_token"); err != nil {
		return err
	}
	return s.repo.DeleteRefreshToken(ctx, input.RefreshToken)
}

func (s *Service) issueTokens(ctx context.Context, userID string) (TokenPair, error) {
	pair, err := s.tokens.Generate(userID)
	if err != nil {
		return TokenPair{}, err
	}
	if err := s.repo.SaveRefreshToken(ctx, userID, pair.RefreshToken, pair.RefreshExpiresAt); err != nil {
		return TokenPair{}, err
	}
	return pair, nil
}
