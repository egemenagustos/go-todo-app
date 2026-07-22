package repository

import (
	"testing"
	"todo-app/domain"
)

func TestMemoryTodoRepository_Create(t *testing.T) {
	repo := NewMemoryTodoRepository()

	todo, err := repo.Create(domain.Todo{
		Title: "Learn Go",
	})

	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if todo.ID != 1 {
		t.Fatalf("expected ID 1, got %d", todo.ID)
	}
}

func TestMemoryTodoRepository_GetByID(t *testing.T) {
	repo := NewMemoryTodoRepository()

	createdTodo, err := repo.Create(domain.Todo{
		Title: "Learn Go",
	})

	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	todo, err := repo.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("get by ID failed: %v", err)
	}

	if todo.Title != "Learn Go" {
		t.Fatalf("expected title %q, got %q", "Learn Go", todo.Title)
	}
}

func TestMemoryTodoRepository_Update(t *testing.T) {
	repo := NewMemoryTodoRepository()

	todo, err := repo.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	todo.Title = "Build a Go API"

	updatedTodo, err := repo.Update(todo)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updatedTodo.Title != "Build a Go API" {
		t.Fatalf("expected updated title %q, got %q",
			"Build a Go API",
			updatedTodo.Title,
		)
	}
}

func TestMemoryTodoRepository_Delete(t *testing.T) {
	repo := NewMemoryTodoRepository()

	todo, err := repo.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if err := repo.Delete(todo.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = repo.GetByID(todo.ID)
	if err != ErrTodoNotFound {
		t.Fatalf("expected ErrTodoNotFound, got %v", err)
	}
}

func TestMemoryTodoRepository_RejectsEmptyTitle(t *testing.T) {
	repo := NewMemoryTodoRepository()

	_, err := repo.Create(domain.Todo{})

	if err != ErrInvalidTodo {
		t.Fatalf("expected ErrInvalidTodo, got %v", err)
	}
}
