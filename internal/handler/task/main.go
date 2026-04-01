package task

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/TaskApi/internal/model"
	"github.com/TaskApi/internal/service"
)

func GetTaskHandler(service *service.TaskService) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var taskResponse []model.Task
		taskResponse = service.GetTasks()

		w.WriteHeader(http.StatusOK)
		if json.NewEncoder(w).Encode(taskResponse) != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}

func CreateTaskHandler(service *service.TaskService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var response model.Task

		// Creates the decoder and Blocks different fields
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&response); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		newTask, err := service.CreateTask(response)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
		if json.NewEncoder(w).Encode(newTask) != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}

func GetTaskByIdHandler(service *service.TaskService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idString := r.PathValue("id")
		id, err := strconv.ParseUint(idString, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		task, err := service.GetTaskById(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		if json.NewEncoder(w).Encode(task) != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}

func UpdateTaskStatusHandler(service *service.TaskService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idString := r.PathValue("id")
		id, err := strconv.ParseUint(idString, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		var newStatus model.UpdateTaskRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&newStatus); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		task, err := service.UpdateTaskStatus(id, newStatus)
		if err != nil {
			if err.Error() == "task not found" {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		if json.NewEncoder(w).Encode(task) != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
