package handler

import (
	"encoding/json"
	"net/http"
	"todo-app/domain"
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
	mux.HandleFunc("/todos", h.handleTodos)
}

func (h *TodoHandler) handleTodos(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.Method {
	case http.MethodGet:
		h.getAll(w)
	case http.MethodPost:
		h.create(w, r)
	default:
		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
	}
}

func (h *TodoHandler) getAll(w http.ResponseWriter) {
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

func (h *TodoHandler) create(
	w http.ResponseWriter,
	r *http.Request,
) {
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

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
