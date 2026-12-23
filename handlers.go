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
	if newTask.Id <= 0 {
		http.Error(w, "айди меньше нуля", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	w.WriteHeader(http.StatusOK)

	taskList = append(taskList, newTask)
	json.NewEncoder(w).Encode(newTask)

}

func DeleteTasks(w http.ResponseWriter, r *http.Request) {

	var deleteTask Task
	err := json.NewDecoder(r.Body).Decode(&deleteTask)
	if err != nil {
		http.Error(w, "ошибка удаления", http.StatusBadRequest)
		fmt.Println(err)
		return
	}

	for i, task := range taskList {
		if task.Id == deleteTask.Id {
			taskList = append(taskList[:i], taskList[i+1:]...)
			break
		}

	}
	w.WriteHeader(http.StatusOK)
}

func CompletedTask(w http.ResponseWriter, r *http.Request) {

	var completedTask Task
	err := json.NewDecoder(r.Body).Decode(&completedTask)
	if err != nil {
		http.Error(w, "ошибка завершения задачи", http.StatusBadRequest)
		fmt.Println(err)
		return
	}
	for i, task := range taskList {
		if completedTask.Id == task.Id {
			if task.Completed == false {
				taskList[i].Completed = true
				break
			} else {
				taskList[i].Completed = false
				break

			}
		}

	}
	w.WriteHeader(http.StatusOK)
}
func GetOneTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	var oneTask Task

	err := json.NewDecoder(r.Body).Decode(&oneTask)
	if err != nil {
		http.Error(w, "ошибка получения 1й задачи", http.StatusBadRequest)
		fmt.Println(err)
		return
	}

	for _, task := range taskList {
		if task.Id == oneTask.Id {
			_ = json.NewEncoder(w).Encode(task)
			break
		}

	}
	w.WriteHeader(http.StatusOK)

}
