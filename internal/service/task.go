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

func (service *TaskService) GetTaskById(id uint64) (model.Task, error) {
	value, ok := service.store.GetTaskById(id)
	if !ok {
		return model.Task{}, errors.New("task not found")
	}
	return value, nil
}

func (service *TaskService) UpdateTaskStatus(id uint64, newStatus model.UpdateTaskRequest) (model.Task, error) {
	if newStatus.Status != nil && !newStatus.Status.IsValid() {
		return model.Task{}, errors.New("invalid task status")
	}
	task, ok := service.store.UpdateTaskStatus(id, newStatus)
	if !ok {
		return model.Task{}, errors.New("task not found")
	}
	return task, nil
}
