package store

import (
	"sync"

	"github.com/TaskApi/internal/model"
)

// TaskStore tasks saved in memory
type TaskStore struct {
	Mu     sync.Mutex
	Tasks  []model.Task
	NextID uint64
}
