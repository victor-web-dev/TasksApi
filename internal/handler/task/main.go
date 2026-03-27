package task

import (
	"encoding/json"
	"net/http"

	"github.com/TaskApi/internal/model"
	"github.com/TaskApi/internal/service"
)

func GetTaskHandler(service *service.TaskService) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var taskResponse []model.Task
		taskResponse, err := service.GetTasks()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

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

		newTask := service.CreateTask(response)

		w.WriteHeader(http.StatusCreated)
		if json.NewEncoder(w).Encode(newTask) != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}
}
