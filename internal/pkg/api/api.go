package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"project/internal/pkg/db"
	"project/internal/pkg/services"
	"strconv"
	"time"
)

const dateFormat = "20060102"

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", taskDoneHandler)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Неверный метод запроса", http.StatusMethodNotAllowed)
		return
	}
	var now, date, repeat string
	now = r.URL.Query().Get("now")
	date = r.URL.Query().Get("date")
	repeat = r.URL.Query().Get("repeat")

	if now == "" {
		now = time.Now().Format(dateFormat)
	}

	nowTime, err := time.Parse(dateFormat, now)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}

	newDate, err := services.NextDate(nowTime, date, repeat)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}
	dateNumber, err := strconv.Atoi(newDate)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dateNumber)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		GetTaskHandler(w, r)
	case http.MethodPut:
		UpdateTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	}
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}

	taskService, err := services.CheckDate(task)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(taskService)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]any{"id": id}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Ошибка кодирования ответа", http.StatusInternalServerError)
		return
	}
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		BadRequestAnswer(w, errors.New("Не указан идентификатор задачи"), http.StatusBadRequest)
		return
	}

	taskService, err := services.CheckDate(task)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(taskService)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}

	WriteJson(w, map[string]interface{}{})
}

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		BadRequestAnswer(w, errors.New("Не указан идентификатор задачи"), http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}

	if task == nil {
		BadRequestAnswer(w, errors.New("Задача не найдена"), http.StatusNotFound)
		return
	}

	WriteJson(w, task)
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		BadRequestAnswer(w, errors.New("не указан id"), http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}

	WriteJson(w, map[string]interface{}{})
}

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		BadRequestAnswer(w, fmt.Errorf("метод не поддерживается"), http.StatusMethodNotAllowed)
		return
	}
	tasks, err := db.Tasks(50)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	WriteJson(w, TasksResp{
		Tasks: tasks,
	})
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		BadRequestAnswer(w, errors.New("не указан id"), http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		BadRequestAnswer(w, err, http.StatusInternalServerError)
		return
	}
	if task == nil {
		BadRequestAnswer(w, errors.New("задача не найдена"), http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			BadRequestAnswer(w, err, http.StatusInternalServerError)
			return
		}
	} else {
		next, err := services.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			BadRequestAnswer(w, err, http.StatusInternalServerError)
			return
		}
		err = db.UpdateDate(id, next)
		if err != nil {
			BadRequestAnswer(w, err, http.StatusInternalServerError)
			return
		}
	}
	WriteJson(w, map[string]interface{}{})
}
