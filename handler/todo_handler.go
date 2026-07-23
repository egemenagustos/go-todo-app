package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"todo-app/domain"
	"todo-app/repository"
	"todo-app/service"
)

type TodoHandler struct {
	todoService service.ITodoService
}

func NewTodoHandler(todoService service.ITodoService) *TodoHandler {
	return &TodoHandler{
		todoService: todoService,
	}
}

func (h *TodoHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", h.getAll)
	mux.HandleFunc("POST /todos", h.create)
	mux.HandleFunc("GET /todos/{id}", h.handleTodoByID)
	mux.HandleFunc("PUT /todos/{id}", h.update)
	mux.HandleFunc("DELETE /todos/{id}", h.delete)
}

func (h *TodoHandler) getAll(w http.ResponseWriter, r *http.Request) {
	todos, err := h.todoService.GetAll()

	if err != nil {
		http.Error(
			w,
			"failed to get todos",
			http.StatusInternalServerError,
		)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

func (h *TodoHandler) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	idText := strings.TrimPrefix(r.URL.Path, "/todos/")

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"invalid todo id",
			http.StatusBadRequest,
		)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	todo, err := h.todoService.GetByID(id)

	if err != nil {
		if errors.Is(err, repository.ErrTodoNotFound) {
			http.Error(
				w,
				"todo not found",
				http.StatusNotFound,
			)
			return
		}

		http.Error(
			w,
			"failed to get todo",
			http.StatusInternalServerError,
		)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func (h *TodoHandler) create(w http.ResponseWriter, r *http.Request) {
	var todo domain.Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	createdTodo, err := h.todoService.Create(todo)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(w, http.StatusCreated, createdTodo)
}

func (h *TodoHandler) update(w http.ResponseWriter, r *http.Request) {
	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)
	if err != nil {
		http.Error(
			w,
			"invalid todo id",
			http.StatusBadRequest,
		)
		return
	}

	var todo domain.Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	todo.ID = id

	updatedTodo, err := h.todoService.Update(todo)
	if err != nil {
		if errors.Is(err, repository.ErrTodoNotFound) {
			http.Error(
				w,
				"todo not found",
				http.StatusNotFound,
			)
			return
		}

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(w, http.StatusOK, updatedTodo)
}

func (h *TodoHandler) delete(w http.ResponseWriter, r *http.Request) {
	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"invalid todo id",
			http.StatusBadRequest,
		)
		return
	}

	if err := h.todoService.Delete(id); err != nil {
		if errors.Is(err, repository.ErrTodoNotFound) {
			http.Error(
				w,
				"todo not found",
				http.StatusNotFound,
			)
			return
		}

		http.Error(
			w,
			"failed to delete todo",
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
