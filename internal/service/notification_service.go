package service

import (
	"context"
	"errors"
	"time"

	"quokka/internal/models"
	"quokka/internal/repository"
)

type NotificationService struct {
	notificationRepo repository.NotificationRepository
	userRepo         repository.UserRepository
}

func NewNotificationService(
	notificationRepo repository.NotificationRepository,
	userRepo repository.UserRepository,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

func (s *NotificationService) Create(ctx context.Context, req *models.CreateNotificationRequest) (string, error) {
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil || user == nil {
		return "", errors.New("user not found")
	}

	notification := &models.Notification{
		UserID:    req.UserID,
		Type:      req.Type,
		FromUser:  req.FromUser,
		PostID:    req.PostID,
		Message:   req.Message,
		Read:      false,
		CreatedAt: time.Now(),
	}

	return s.notificationRepo.Create(ctx, notification)
}

func (s *NotificationService) GetByUserID(ctx context.Context, userID string) ([]*models.Notification, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}

	return s.notificationRepo.GetByUserID(ctx, userID)
}

func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID, userID string) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return err
	}
	if notification == nil {
		return errors.New("notification not found")
	}

	// Verifica se a notificação pertence ao usuário
	if notification.UserID != userID {
		return errors.New("unauthorized: notification does not belong to user")
	}

	return s.notificationRepo.MarkAsRead(ctx, notificationID)
}

func (s *NotificationService) Delete(ctx context.Context, notificationID, userID string) error {
	notification, err := s.notificationRepo.GetByID(ctx, notificationID)
	if err != nil {
		return err
	}
	if notification == nil {
		return errors.New("notification not found")
	}

	// Verifica se a notificação pertence ao usuário
	if notification.UserID != userID {
		return errors.New("unauthorized: notification does not belong to user")
	}

	return s.notificationRepo.Delete(ctx, notificationID)
}
