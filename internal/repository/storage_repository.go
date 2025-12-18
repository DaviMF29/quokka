package repository

import "quokka/internal/database"

type storageRepository struct {
	firebase *database.FirebaseStorage
}

func NewStorageRepository(firebase *database.FirebaseStorage) StorageRepository {
	return &storageRepository{
		firebase: firebase,
	}
}

func (r *storageRepository) UploadImage(localPath, destinationPath string) (string, error) {
	return r.firebase.UploadImage(localPath, destinationPath)
}

func (r *storageRepository) DeleteImage(fileName string) error {
	return r.firebase.DeleteImage(fileName)
}
