package repository

import (
	"blogging-platform-api/models"
	"errors"
)

var (
	ErrPostNotFound = errors.New("post not found")
)

type PostRepository interface {
	Create(post *models.Post) (*models.Post, error)
	GetByID(id int) (*models.Post, error)
	GetAll(searchTerm string) ([]models.Post, error)
	Update(id int, post *models.Post) (*models.Post, error)
	Delete(id int) error
}
