package database

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"quokka/internal/config"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/storage"
	"google.golang.org/api/option"
)

type FirebaseStorage struct {
	bucket *storage.BucketHandle
}

func NewFirebaseStorage(cfg *config.Config) (*FirebaseStorage, error) {
	ctx := context.Background()

	opt := option.WithCredentialsFile(cfg.Firebase.CredentialsPath)
	config := &firebase.Config{
		StorageBucket: cfg.Firebase.StorageBucket,
	}

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		return nil, fmt.Errorf("error initializing firebase app: %w", err)
	}

	client, err := app.Storage(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting storage client: %w", err)
	}

	bucket, err := client.DefaultBucket()
	if err != nil {
		return nil, fmt.Errorf("error getting default bucket: %w", err)
	}

	log.Println("Connected to Firebase Storage successfully!")

	return &FirebaseStorage{
		bucket: bucket,
	}, nil
}

func (fs *FirebaseStorage) UploadImage(localPath, destinationPath string) (string, error) {
	ctx := context.Background()

	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	obj := fs.bucket.Object(destinationPath)
	writer := obj.NewWriter(ctx)

	if _, err := io.Copy(writer, file); err != nil {
		return "", fmt.Errorf("error copying file to bucket: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("error closing writer: %w", err)
	}

	if err := obj.ACL().Set(ctx, storage.AllUsers, storage.RoleReader); err != nil {
		return "", fmt.Errorf("error making file public: %w", err)
	}

	attrs, err := obj.Attrs(ctx)
	if err != nil {
		return "", fmt.Errorf("error getting object attributes: %w", err)
	}

	return attrs.MediaLink, nil
}

func (fs *FirebaseStorage) DeleteImage(fileName string) error {
	ctx := context.Background()
	obj := fs.bucket.Object(fileName)

	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("error deleting file: %w", err)
	}

	return nil
}
