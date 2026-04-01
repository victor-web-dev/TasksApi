package http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/TaskApi/internal/handler/task"
	"github.com/TaskApi/internal/service"
	"github.com/TaskApi/internal/store"
)

const port string = ":3001"

// Init starts the api
func Init() {
	// tasks saved in memory
	storeTask := store.NewTaskStore()
	taskService := service.NewTaskService(storeTask)

	http.HandleFunc("GET /health", health)

	http.HandleFunc("GET /tasks", task.GetTaskHandler(taskService))
	http.HandleFunc("GET /tasks/{id}", task.GetTaskByIdHandler(taskService))

	http.HandleFunc("POST /tasks", task.CreateTaskHandler(taskService))

	http.HandleFunc("PATCH /tasks/{id}", task.UpdateTaskStatusHandler(taskService))

	fmt.Printf(`Listening on port %s`, port)
	//Listen to port
	log.Fatal(http.ListenAndServe(port, nil))
}

// HealthResponse Represents the response of the health handler function.
//
// Status should return a string explaining the server status. (Usually, OK is used)
type HealthResponse struct {
	Status string `json:"status"`
}

// health checks if the api service is running,
// it should return a HealthResponse, or 500.
func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := HealthResponse{Status: "OK"}

	if json.NewEncoder(w).Encode(status) != nil {
		//log.Error
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
