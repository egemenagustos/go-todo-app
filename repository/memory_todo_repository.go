package repository

import (
	"errors"
	"sync"
	"todo-app/domain"
)

var (
	ErrTodoNotFound = errors.New("todo not found")
	ErrInvalidTodo  = errors.New("todo title cannot be empty")
)

type MemoryTodoRepository struct {
	mu     sync.Mutex
	todos  map[int]domain.Todo
	nextID int
}

func NewMemoryTodoRepository() *MemoryTodoRepository {
	return &MemoryTodoRepository{
		todos:  make(map[int]domain.Todo),
		nextID: 1,
	}
}

func (r *MemoryTodoRepository) GetAll() ([]domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	todos := make([]domain.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *MemoryTodoRepository) GetByID(id int) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	todo, exists := r.todos[id]
	if !exists {
		return domain.Todo{}, ErrTodoNotFound
	}

	return todo, nil
}

func (r *MemoryTodoRepository) Create(todo domain.Todo) (domain.Todo, error) {
	if todo.Title == "" {
		return domain.Todo{}, ErrInvalidTodo
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	todo.ID = r.nextID
	r.nextID++

	r.todos[todo.ID] = todo

	return todo, nil
}

func (r *MemoryTodoRepository) Update(todo domain.Todo) (domain.Todo, error) {
	if todo.Title == "" {
		return domain.Todo{}, ErrInvalidTodo
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[todo.ID]; !exists {
		return domain.Todo{}, ErrTodoNotFound
	}

	r.todos[todo.ID] = todo

	return todo, nil
}

func (r *MemoryTodoRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id]; !exists {
		return ErrTodoNotFound
	}

	delete(r.todos, id)

	return nil
}
