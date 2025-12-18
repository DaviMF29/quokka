package service

import (
	"context"
	"errors"
	"time"

	"quokka/internal/models"
	"quokka/internal/repository"
)

type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
}

func NewCommentService(
	commentRepo repository.CommentRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

func (s *CommentService) Create(ctx context.Context, req *models.CreateCommentRequest) (string, error) {
	post, err := s.postRepo.GetByID(ctx, req.PostID)
	if err != nil || post == nil {
		return "", errors.New("post not found")
	}

	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil || user == nil {
		return "", errors.New("user not found")
	}

	if len(req.Text) > 300 {
		return "", errors.New("text exceeds maximum length of 300 characters")
	}

	comment := &models.Comment{
		PostID:    req.PostID,
		UserID:    req.UserID,
		Username:  req.Username,
		Text:      req.Text,
		CreatedAt: time.Now(),
	}

	commentID, err := s.commentRepo.Create(ctx, comment)
	if err != nil {
		return "", err
	}

	if err := s.postRepo.AddComment(ctx, req.PostID, commentID); err != nil {
		return "", err
	}

	return commentID, nil
}

func (s *CommentService) GetByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil || post == nil {
		return nil, errors.New("post not found")
	}

	return s.commentRepo.GetByPostID(ctx, postID)
}

func (s *CommentService) Delete(ctx context.Context, commentID, userID string) error {
	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment == nil {
		return errors.New("comment not found")
	}

	if comment.UserID != userID {
		return errors.New("unauthorized: comment does not belong to user")
	}

	if err := s.postRepo.RemoveComment(ctx, comment.PostID, commentID); err != nil {
		return err
	}

	return s.commentRepo.Delete(ctx, commentID)
}
