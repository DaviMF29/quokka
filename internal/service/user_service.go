package service

import (
	"context"
	"errors"
	"fmt"

	"quokka/internal/models"
	"quokka/internal/repository"
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) GetByID(ctx context.Context, id string) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) GetAll(ctx context.Context) ([]*models.User, error) {
	return s.userRepo.GetAll(ctx)
}

func (s *UserService) Update(ctx context.Context, id string, req *models.UpdateUserRequest) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	updates := make(map[string]interface{})
	if req.Username != nil {
		existingUser, err := s.userRepo.GetByUsername(ctx, *req.Username)
		if err != nil {
			return fmt.Errorf("error checking username: %w", err)
		}
		if existingUser != nil && existingUser.ID != id {
			return errors.New("username already in use")
		}
		updates["username"] = *req.Username
	}
	if req.Email != nil {
		existingUser, err := s.userRepo.GetByEmail(ctx, *req.Email)
		if err != nil {
			return fmt.Errorf("error checking email: %w", err)
		}
		if existingUser != nil && existingUser.ID != id {
			return errors.New("email already in use")
		}
		updates["email"] = *req.Email
	}
	if req.Image != nil {
		updates["image"] = *req.Image
	}

	return s.userRepo.Update(ctx, id, updates)
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}
	return s.userRepo.Delete(ctx, id)
}

func (s *UserService) Follow(ctx context.Context, userID, targetID string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	target, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil || target == nil {
		return errors.New("target user not found")
	}

	if err := s.userRepo.AddFollowing(ctx, userID, targetID); err != nil {
		return err
	}

	return s.userRepo.AddFollower(ctx, targetID, userID)
}

func (s *UserService) Unfollow(ctx context.Context, userID, targetID string) error {
	if err := s.userRepo.RemoveFollowing(ctx, userID, targetID); err != nil {
		return err
	}

	return s.userRepo.RemoveFollower(ctx, targetID, userID)
}
