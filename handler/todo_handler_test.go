package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo-app/domain"
	"todo-app/repository"
	"todo-app/service"
)

func setupTestHandler() *TodoHandler {
	repo := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(repo)

	return NewTodoHandler(todoService)
}

func TestGetTodoByID(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(repo)
	todoHandler := NewTodoHandler(todoService)

	createdTodo, err := todoService.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/todos/1",
		nil,
	)

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	if createdTodo.ID != 1 {
		t.Fatalf("expected created todo ID 1, got %d", createdTodo.ID)
	}
}

func TestGetAllTodos_ReturnsEmptyList(t *testing.T) {
	todoHandler := setupTestHandler()

	request := httptest.NewRequest(
		http.MethodGet,
		"/todos",
		nil,
	)

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	if response.Body.String() != "[]\n" {
		t.Fatalf(
			"expected empty JSON array, got %s",
			response.Body.String(),
		)
	}
}

func TestGetAllTodos_ReturnsTodos(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(repo)
	todoHandler := NewTodoHandler(todoService)

	_, err := todoService.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create first todo failed: %v", err)
	}

	_, err = todoService.Create(domain.Todo{
		Title: "Build Todo API",
	})
	if err != nil {
		t.Fatalf("create second todo failed: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/todos",
		nil,
	)

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var todos []domain.Todo

	if err := json.NewDecoder(response.Body).Decode(&todos); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	if len(todos) != 2 {
		t.Fatalf("expected 2 todos, got %d", len(todos))
	}
}

func TestCreateTodo_ReturnsCreatedTodo(t *testing.T) {
	todoHandler := setupTestHandler()

	requestBody := `{
		"title": "Learn Go",
		"completed": false
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusCreated,
			response.Code,
		)
	}

	var createdTodo domain.Todo

	if err := json.NewDecoder(response.Body).Decode(&createdTodo); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	if createdTodo.ID != 1 {
		t.Fatalf("expected ID 1, got %d", createdTodo.ID)
	}

	if createdTodo.Title != "Learn Go" {
		t.Fatalf(
			"expected title %q, got %q",
			"Learn Go",
			createdTodo.Title,
		)
	}

	if createdTodo.Completed {
		t.Fatal("expected todo to be incomplete")
	}
}

func TestCreateTodo_ReturnsBadRequestForInvalidJSON(t *testing.T) {
	todoHandler := setupTestHandler()

	request := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		strings.NewReader(`{"title":`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestCreateTodo_ReturnsBadRequestForEmptyTitle(t *testing.T) {
	todoHandler := setupTestHandler()

	requestBody := `{
		"title": "",
		"completed": false
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestTodos_ReturnsMethodNotAllowed(t *testing.T) {
	todoHandler := setupTestHandler()

	request := httptest.NewRequest(
		http.MethodPatch,
		"/todos",
		nil,
	)

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusMethodNotAllowed,
			response.Code,
		)
	}
}

func TestUpdateTodo_ReturnsUpdatedTodo(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(repo)
	todoHandler := NewTodoHandler(todoService)

	createdTodo, err := todoService.Create(domain.Todo{
		Title:     "Learn Go",
		Completed: false,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	requestBody := `{
		"title": "Learn advanced Go",
		"completed": true
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/todos/1",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	var updatedTodo domain.Todo

	if err := json.NewDecoder(response.Body).Decode(&updatedTodo); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	if updatedTodo.ID != createdTodo.ID {
		t.Fatalf(
			"expected ID %d, got %d",
			createdTodo.ID,
			updatedTodo.ID,
		)
	}

	if updatedTodo.Title != "Learn advanced Go" {
		t.Fatalf(
			"expected updated title %q, got %q",
			"Learn advanced Go",
			updatedTodo.Title,
		)
	}

	if !updatedTodo.Completed {
		t.Fatal("expected todo to be completed")
	}
}

func TestUpdateTodo_ReturnsNotFound(t *testing.T) {
	todoHandler := setupTestHandler()

	requestBody := `{
		"title": "Unknown todo",
		"completed": true
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/todos/999",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			response.Code,
		)
	}
}

func TestUpdateTodo_ReturnsBadRequestForInvalidID(t *testing.T) {
	todoHandler := setupTestHandler()

	requestBody := `{
		"title": "Learn Go",
		"completed": true
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/todos/abc",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestUpdateTodo_ReturnsBadRequestForInvalidJSON(t *testing.T) {
	todoHandler := setupTestHandler()

	request := httptest.NewRequest(
		http.MethodPut,
		"/todos/1",
		strings.NewReader(`{"title":`),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}
}

func TestUpdateTodo_ReturnsBadRequestForEmptyTitle(t *testing.T) {
	repo := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(repo)
	todoHandler := NewTodoHandler(todoService)

	createdTodo, err := todoService.Create(domain.Todo{
		Title: "Learn Go",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	requestBody := `{
		"title": "",
		"completed": true
	}`

	request := httptest.NewRequest(
		http.MethodPut,
		"/todos/1",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			response.Code,
		)
	}

	storedTodo, err := todoService.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("get by ID failed: %v", err)
	}

	if storedTodo.Title != "Learn Go" {
		t.Fatalf(
			"expected original title %q, got %q",
			"Learn Go",
			storedTodo.Title,
		)
	}
}

func TestGetTodoByID_ReturnsNotFound(t *testing.T) {
	todoHandler := setupTestHandler()

	request := httptest.NewRequest(
		http.MethodGet,
		"/todos/999",
		nil,
	)

	response := httptest.NewRecorder()

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d",
			http.StatusNotFound,
			response.Code,
		)
	}
}
