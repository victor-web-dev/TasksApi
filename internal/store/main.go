package store

import "github.com/TaskApi/internal/model"

// TaskStore tasks saved in memory
type TaskStore struct {
	Tasks  []model.Task
	NextID uint64
}

// still gotta fix the concurrency risk to avoid multiple writes in the same variable.
