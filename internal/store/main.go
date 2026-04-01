package store

import (
	"sync"

	"github.com/TaskApi/internal/model"
)

// TaskStore tasks saved in memory
type TaskStore struct {
	mu     sync.Mutex
	tasks  []model.Task
	nextID uint64
}

// NewTaskStore returns *TaskStore with initialized values.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make([]model.Task, 0),
		nextID: 0,
	}
}

// AddTask save a new task and returns the task saved.
func (s *TaskStore) AddTask(task model.Task) model.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	//guarantees that the ID number is correct
	task.ID = s.nextID
	s.tasks = append(s.tasks, task)
	return task
}

// GetAllTasks returns a slice with all saved tasks, returns an empty slice if there's no tasks.
func (s *TaskStore) GetAllTasks() []model.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	copyTasks := make([]model.Task, len(s.tasks))
	copy(copyTasks, s.tasks)

	return copyTasks
}

func (s *TaskStore) GetTaskById(id uint64) (model.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, task := range s.tasks {
		if task.ID == id {
			return task, true
		}
	}
	return model.Task{}, false
}

func (s *TaskStore) UpdateTaskStatus(id uint64, newStatus model.UpdateTaskRequest) (model.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, task := range s.tasks {
		if task.ID == id {
			if newStatus.Status != nil {
				task.Status = *newStatus.Status
			}

			s.tasks[i] = task
			return task, true
		}
	}

	return model.Task{}, false
}
