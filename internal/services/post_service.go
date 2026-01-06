package services

import "github.com/Zaid737/Blogify-API/internal/models"

type PostService struct {
	repo PostRepository
}

type PostRepository interface {
	Create(models.Post) (models.Post, error)
	FindAll() ([]models.Post, error)
	FindByID(int) (models.Post, error)
}

func NewPostService(repo PostRepository) *PostService {
	return &PostService{repo : repo}
}

func (s *PostService) CreatePost(post models.Post) (models.Post, error) {
	if post.Title == "" || post.Content == "" {
		return post, models.ErrInvalidInput
	}
	return s.repo.Create(post)
}

func (s *PostService) GetPosts() ([]models.Post, error) {
	return s.repo.FindAll()
}

func (s *PostService) GetPostByID(id int) (models.Post, error) {
	return s.repo.FindByID(id)
}