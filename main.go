package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/tasks", GetTasks)
	r.Get("/tasks/count", GetTasksCount)
	r.Get("/tasks/searchTitle", GetSearchTaskTitle)
	r.Post("/tasks", PostTasks)
	r.Delete("/tasks", DeleteTasks)
	r.Put("/tasks", CompletedTask)
	r.Get("/1tasks", GetOneTask)

	fmt.Println("сервер запущен")
	http.ListenAndServe("0.0.0.0:3000", r)
}
