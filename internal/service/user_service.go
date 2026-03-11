package service

import "demo-week2/internal/repository"

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *userService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) GetUsername(id int) string {
	return s.repo.GetUser(id)
}
