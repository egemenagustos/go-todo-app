package service

import (
	"todo-app/domain"
	"todo-app/repository"
)

type ITodoService interface {
	GetAll() ([]domain.Todo, error)
	GetByID(id int) (domain.Todo, error)
	Create(todo domain.Todo) (domain.Todo, error)
	Update(todo domain.Todo) (domain.Todo, error)
	Delete(id int) error
}

type todoService struct {
	repo repository.ITodoRepository
}

func NewTodoService(repo repository.ITodoRepository) ITodoService {
	return &todoService{
		repo: repo,
	}
}

func (s *todoService) GetAll() ([]domain.Todo, error) {
	return s.repo.GetAll()
}

func (s *todoService) GetByID(id int) (domain.Todo, error) {
	return s.repo.GetByID(id)
}

func (s *todoService) Create(todo domain.Todo) (domain.Todo, error) {
	return s.repo.Create(todo)
}

func (s *todoService) Update(todo domain.Todo) (domain.Todo, error) {
	return s.repo.Update(todo)
}

func (s *todoService) Delete(id int) error {
	return s.repo.Delete(id)
}
