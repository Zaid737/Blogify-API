package services

import(
	"github.com/Zaid737/Blogify-API/internal/models"
	"github.com/Zaid737/Blogify-API/internal/repository"
)

type UserService struct{
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo : repo}
}

func (s *UserService) CreateUser(user models.User) (models.User, error) {
	if user.Name == "" || user.Email == "" {
		return user, models.ErrInvalidInput
	}

	created, err := s.repo.Create(user)
	if err != nil {
		return user, err
	}
	return created, nil
}

func (s *UserService) GetUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) GetUserByID(id int) (models.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) GetUserByEmail(email string) (models.User, error) {
	if email == "" {
		return models.User{}, models.ErrInvalidInput
	}
	return s.repo.FindByEmail(email)
}

func (s *UserService) UpdateUser(id int ,user models.User) (models.User, error) {
	if user.Name == "" || user.Email == "" {
		return user, models.ErrInvalidInput
	}
	return s.repo.Update(id, user)
}

func (s *UserService) DeleteUser(id int) error {
	return s.repo.Delete(id)
}