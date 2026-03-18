package repository

import (
	"blogging-platform-api/models"
	"strings"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu     sync.RWMutex
	posts  map[int]*models.Post
	nextID int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		posts:  make(map[int]*models.Post),
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(post *models.Post) (*models.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	post.ID = r.nextID
	r.nextID++

	stored := *post
	r.posts[post.ID] = &stored

	return post, nil
}

func (r *MemoryRepository) GetByID(id int) (*models.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	post, exists := r.posts[id]
	if !exists {
		return nil, ErrPostNotFound
	}

	result := *post
	return &result, nil
}

func (r *MemoryRepository) GetAll(searchTerm string) ([]models.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Post, 0, len(r.posts))
	searchLower := strings.ToLower(searchTerm)

	for _, post := range r.posts {
		if searchTerm == "" {
			result = append(result, *post)
			continue
		}

		if strings.Contains(strings.ToLower(post.Title), searchLower) ||
			strings.Contains(strings.ToLower(post.Content), searchLower) ||
			strings.Contains(strings.ToLower(post.Category), searchLower) {
			result = append(result, *post)
		}
	}

	return result, nil
}

func (r *MemoryRepository) Update(id int, post *models.Post) (*models.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.posts[id]
	if !exists {
		return nil, ErrPostNotFound
	}

	existing.Title = post.Title
	existing.Content = post.Content
	existing.Category = post.Category
	existing.Tags = post.Tags
	existing.UpdatedAt = time.Now().UTC()

	result := *existing
	return &result, nil
}

func (r *MemoryRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.posts[id]; !exists {
		return ErrPostNotFound
	}

	delete(r.posts, id)
	return nil
}
