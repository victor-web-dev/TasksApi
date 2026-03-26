package http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/TaskApi/internal/handler/task"
)

const port string = ":3001"

// Init starts the api
func Init() {

	http.HandleFunc("GET /health", health)

	http.HandleFunc("GET /tasks", task.GetTaskHandler)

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
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := HealthResponse{Status: "OK"}

	if json.NewEncoder(w).Encode(status) != nil {
		//log.Error
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
