package main

import (
	"log"
	"net/http"
	"todo-app/handler"
	"todo-app/repository"
	"todo-app/service"
)

func main() {
	todoRepository := repository.NewMemoryTodoRepository()
	todoService := service.NewTodoService(todoRepository)
	todoHandler := handler.NewTodoHandler(todoService)

	mux := http.NewServeMux()

	todoHandler.RegisterRoutes(mux)

	log.Println("Server is running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
