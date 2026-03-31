package service

import (
	"errors"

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

	if !task.Status.IsValid() {
		return model.Task{}, errors.New("invalid task status")
	}

	return service.store.AddTask(task), nil
}

func (service *TaskService) GetTasks() []model.Task {
	return service.store.GetAllTasks()
}
