package model

// Status Enum for the Task Status
//
// Pending = 0,
// Running = 1,
// Waiting = 2,
// Finished = 3
//
// Method String() return the string name equivalent to the integer.
//
// Method IsValid() return if Status is a valid option.
type Status int

const (
	Pending Status = iota
	Running
	Waiting
	Finished
)

func (s Status) String() string {
	if !s.IsValid() {
		return "Unknown"
	}
	return []string{"pending", "running", "waiting", "finished"}[s]
}

func (s Status) IsValid() bool {
	switch s {
	case Pending, Running, Waiting, Finished:
		return true
	}
	return false
}

func (s Status) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

type Task struct {
	ID     uint64 `json:"id"`
	Status Status `json:"status"`
}
