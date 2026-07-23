package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"todo-app/database"
	"todo-app/handler"
	"todo-app/repository"
	"todo-app/service"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environmet variables")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	ctx := context.Background()

	dbPool, err := database.NewPostgresPool(ctx, databaseURL)

	if err != nil {
		log.Fatal(err)
	}

	defer dbPool.Close()

	todoRepository := repository.NewPostgresTodoRepository(dbPool)
	todoService := service.NewTodoService(todoRepository)
	todoHandler := handler.NewTodoHandler(todoService)

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)

	log.Println("Server is running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
