package main

import (
	"encoding/json"
	"net/http"
)

type Task struct {
	Id          int
	Title       string
	Description string
	Completed   bool
}

func GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	w.WriteHeader(http.StatusOK)

	task := Task{}

	_ = json.NewEncoder(w).Encode(task)
}
