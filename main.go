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
	r.Post("/tasks", PostTasks)
	r.Delete("/tasks", DeleteTasks)
	r.Put("/tasks", CompletedTask)
	r.Get("/tasks", GetOneTask)

	fmt.Println("сервер запущен")
	http.ListenAndServe(":3000", r)
}
