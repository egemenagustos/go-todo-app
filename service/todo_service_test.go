package service

import (
	"testing"
	"todo-app/domain"
	"todo-app/repository"
)

func TestTodoService_CreateAndGetByID(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := NewTodoService(repo)

	createdTodo, err := todoService.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	foundTodo, err := todoService.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("get by ID failed: %v", err)
	}

	if foundTodo.Title != "Learn Go" {
		t.Fatalf("expected title %q, got %q",
			"Learn Go",
			foundTodo.Title,
		)
	}
}

func TestTodoService_Delete(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := NewTodoService(repo)

	createdTodo, err := todoService.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if err := todoService.Delete(createdTodo.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = todoService.GetByID(createdTodo.ID)
	if err != repository.ErrTodoNotFound {
		t.Fatalf("expected ErrTodoNotFound, got %v", err)
	}
}
