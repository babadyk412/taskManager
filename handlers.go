package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Task struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

var taskList []Task

func GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	w.WriteHeader(http.StatusOK)

	task := Task{}
	taskList = append(taskList, task)

	_ = json.NewEncoder(w).Encode(taskList)
	//новую функцию дляя добавления задачи в список задач и вызвать в мейне если пришел пост запрос на таск

	//сдеалть заполненин таска даными
}

func PostTasks(w http.ResponseWriter, r *http.Request) {
	var newTask Task
	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		fmt.Println(err)
		return
	}
	if newTask.Title == "" {
		http.Error(w, "пустой title", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	w.WriteHeader(http.StatusOK)

	taskList = append(taskList, newTask)
	json.NewEncoder(w).Encode(newTask)

}
