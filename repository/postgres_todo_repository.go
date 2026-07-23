package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"todo-app/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTodoRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTodoRepository(pool *pgxpool.Pool) *PostgresTodoRepository {
	return &PostgresTodoRepository{
		pool: pool,
	}
}

func (r *PostgresTodoRepository) GetAll() ([]domain.Todo, error) {
	ctx := context.Background()

	const query = `
					SELECT id,title,completed
					FROM todos
					ORDER BY id
					`

	rows, err := r.pool.Query(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("query todos :%w", err)
	}

	defer rows.Close()

	todos := make([]domain.Todo, 0)

	for rows.Next() {
		var todo domain.Todo

		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed); err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}

		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate todos: %w", err)
	}

	return todos, nil
}

func (r *PostgresTodoRepository) GetByID(id int) (domain.Todo, error) {
	ctx := context.Background()

	const query = `
		SELECT id, title, completed
		FROM todos
		WHERE id = $1
	`

	var todo domain.Todo

	err := r.pool.QueryRow(ctx, query, id).Scan(&todo.ID, &todo.Title, &todo.Completed)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, ErrTodoNotFound
		}

		return domain.Todo{}, fmt.Errorf(
			"query todo by ID: %w",
			err,
		)
	}

	return todo, nil
}

func (r *PostgresTodoRepository) Create(todo domain.Todo) (domain.Todo, error) {

	if strings.TrimSpace(todo.Title) == "" {
		return domain.Todo{}, ErrInvalidTodo
	}

	ctx := context.Background()

	const query = `
		INSERT INTO todos (title, completed)
		VALUES ($1, $2)
		RETURNING id, title, completed
	`

	var createdTodo domain.Todo

	err := r.pool.QueryRow(ctx, query, todo.Title, todo.Completed).Scan(&createdTodo.ID, &createdTodo.Title, &createdTodo.Completed)

	if err != nil {
		return domain.Todo{}, fmt.Errorf(
			"create todo: %w",
			err,
		)
	}

	return createdTodo, nil
}

func (r *PostgresTodoRepository) Update(todo domain.Todo) (domain.Todo, error) {

	if strings.TrimSpace(todo.Title) == "" {
		return domain.Todo{}, ErrInvalidTodo
	}

	ctx := context.Background()

	const query = `
		UPDATE todos
		SET title = $2,
		    completed = $3
		WHERE id = $1
		RETURNING id, title, completed
	`

	var updatedTodo domain.Todo

	err := r.pool.QueryRow(ctx, query, todo.ID, todo.Title, todo.Completed).Scan(&updatedTodo.ID, &updatedTodo.Title, &updatedTodo.Completed)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, ErrTodoNotFound
		}

		return domain.Todo{}, fmt.Errorf(
			"update todo: %w",
			err,
		)
	}

	return updatedTodo, nil
}

func (r *PostgresTodoRepository) Delete(id int) error {
	ctx := context.Background()

	const query = `
		DELETE FROM todos
		WHERE id = $1
	`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrTodoNotFound
	}

	return nil
}
