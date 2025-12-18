package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"quokka/internal/config"
	"quokka/internal/models"
	"quokka/internal/repository"

	"github.com/google/uuid"
)

type PostService struct {
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
	storageRepo repository.StorageRepository
	config      *config.Config
}

func NewPostService(
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
	storageRepo repository.StorageRepository,
	cfg *config.Config,
) *PostService {
	return &PostService{
		postRepo:    postRepo,
		userRepo:    userRepo,
		storageRepo: storageRepo,
		config:      cfg,
	}
}

func (s *PostService) Create(ctx context.Context, userID, username, text string, imageFiles []*multipart.FileHeader, isCode bool, language string) (string, error) {
	if len(text) > 500 {
		return "", errors.New("text exceeds maximum length of 500 characters")
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return "", errors.New("user not found")
	}

	if err := os.MkdirAll(s.config.Upload.UploadFolder, 0755); err != nil {
		return "", fmt.Errorf("error creating upload folder: %w", err)
	}

	imageURLs := []string{}
	for _, fileHeader := range imageFiles {
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		if !s.isValidExtension(ext) {
			return "", errors.New("invalid file extension: " + ext)
		}

		uniqueFilename := fmt.Sprintf("%s_%s", uuid.New().String(), fileHeader.Filename)
		localPath := filepath.Join(s.config.Upload.UploadFolder, uniqueFilename)

		file, err := fileHeader.Open()
		if err != nil {
			return "", fmt.Errorf("error opening file: %w", err)
		}
		defer file.Close()

		dst, err := os.Create(localPath)
		if err != nil {
			return "", fmt.Errorf("error creating local file: %w", err)
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			return "", fmt.Errorf("error saving file: %w", err)
		}

		destinationPath := "images/" + uniqueFilename
		imageURL, err := s.storageRepo.UploadImage(localPath, destinationPath)
		if err != nil {
			return "", fmt.Errorf("error uploading to firebase: %w", err)
		}

		imageURLs = append(imageURLs, imageURL)

		os.Remove(localPath)
	}

	post := &models.Post{
		UserID:    userID,
		Username:  username,
		Text:      text,
		CreatedAt: time.Now(),
		Images:    imageURLs,
		Likes:     0,
		Comments:  []string{},
		IsCode:    isCode,
		Language:  language,
	}

	postID, err := s.postRepo.Create(ctx, post)
	if err != nil {
		return "", err
	}

	if err := s.userRepo.AddPost(ctx, userID, postID); err != nil {
		return "", err
	}

	return postID, nil
}

func (s *PostService) GetByID(ctx context.Context, id string) (*models.Post, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, errors.New("post not found")
	}
	return post, nil
}

func (s *PostService) GetAll(ctx context.Context) ([]*models.Post, error) {
	return s.postRepo.GetAll(ctx)
}

func (s *PostService) GetAllPaginated(ctx context.Context, page, limit int) ([]*models.Post, error) {
	if page <= 0 {
		return nil, errors.New("invalid page number")
	}
	if limit <= 0 {
		limit = 10
	}
	return s.postRepo.GetAllPaginated(ctx, page, limit)
}

func (s *PostService) GetByUserID(ctx context.Context, userID string) ([]*models.Post, error) {
	return s.postRepo.GetByUserID(ctx, userID)
}

func (s *PostService) Update(ctx context.Context, postID, userID, newText string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return err
	}
	if post == nil {
		return errors.New("post not found")
	}

	// Verifica se o post pertence ao usuário
	if post.UserID != userID {
		return errors.New("unauthorized: post does not belong to user")
	}

	if post.Text == newText {
		return errors.New("no changes detected")
	}

	if len(newText) > 500 {
		return errors.New("text exceeds maximum length of 500 characters")
	}

	updates := map[string]interface{}{
		"text": newText,
	}

	return s.postRepo.Update(ctx, postID, updates)
}

func (s *PostService) Delete(ctx context.Context, postID, userID string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return err
	}
	if post == nil {
		return errors.New("post not found")
	}

	// Verifica se o post pertence ao usuário
	if post.UserID != userID {
		return errors.New("unauthorized: post does not belong to user")
	}

	if err := s.userRepo.RemovePost(ctx, userID, postID); err != nil {
		return err
	}

	return s.postRepo.Delete(ctx, postID)
}

func (s *PostService) LikePost(ctx context.Context, postID, userID string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil || post == nil {
		return errors.New("post not found")
	}

	if err := s.userRepo.AddLikedPost(ctx, userID, postID); err != nil {
		return err
	}

	return s.postRepo.IncrementLikes(ctx, postID)
}

func (s *PostService) UnlikePost(ctx context.Context, postID, userID string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil || post == nil {
		return errors.New("post not found")
	}

	if err := s.userRepo.RemoveLikedPost(ctx, userID, postID); err != nil {
		return err
	}

	return s.postRepo.DecrementLikes(ctx, postID)
}

func (s *PostService) isValidExtension(ext string) bool {
	ext = strings.TrimPrefix(ext, ".")
	for _, allowed := range s.config.Upload.AllowedExtensions {
		if ext == allowed {
			return true
		}
	}
	return false
}
