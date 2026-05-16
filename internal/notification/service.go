package notification

import (
	"context"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID, kind, title, message string) error {
	return s.repo.Create(ctx, userID, kind, title, message)
}

func (s *Service) CreateDeadlineReminder(ctx context.Context, userID, taskID, title, message string, remindDate time.Time) error {
	return s.repo.CreateDeadlineReminder(ctx, userID, taskID, title, message, remindDate)
}

func (s *Service) List(ctx context.Context, userID string) ([]Notification, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, notificationID, userID string) error {
	return s.repo.MarkRead(ctx, notificationID, userID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
