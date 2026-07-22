package repository

import "todo-app/domain"

type ITodoRepository interface {
	GetAll() ([]domain.Todo, error)
	GetByID(id int) (domain.Todo, error)
	Create(todo domain.Todo) (domain.Todo, error)
	Update(todo domain.Todo) (domain.Todo, error)
	Delete(id int) error
}
