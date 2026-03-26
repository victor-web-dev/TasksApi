package task

import (
	"encoding/json"
	"net/http"

	"github.com/TaskApi/internal/model"
)

func GetTaskHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskResponse := []model.Task{{ID: 0, Status: 0}, {ID: 1, Status: 1}, {ID: 2, Status: 2}, {ID: 3, Status: 3}}

	if json.NewEncoder(w).Encode(taskResponse) != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
