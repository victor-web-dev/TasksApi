package service

import (
	"github.com/TaskApi/internal/model"
	"github.com/TaskApi/internal/store"
)

type TaskService struct {
	store *store.TaskStore
}

// NewTaskService is a constructor of the tasks service layer
func NewTaskService(store *store.TaskStore) *TaskService {
	return &TaskService{store: store}
}

func (service *TaskService) CreateTask(task model.Task) (model.Task, error) {
	return task, nil
}

func (service *TaskService) GetTasks() ([]model.Task, error) {

	if len(service.store.Tasks) == 0 {
		service.store.Tasks = make([]model.Task, 0)
	}
	return service.store.Tasks, nil
}
