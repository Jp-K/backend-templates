package services

import (
	"errors"

	"chi-app/internal/models"
	"chi-app/internal/repositories"
	"chi-app/internal/schemas"
)

var ErrEmailAlreadyRegistered = errors.New("email already registered")

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(userIn schemas.UserCreate) (*models.User, error) {
	existing, err := s.repo.GetByEmail(userIn.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailAlreadyRegistered
	}
	return s.repo.Create(userIn)
}

func (s *UserService) ListUsers(limit int) ([]models.User, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.List(limit)
}
