package models

const (
	FileName         = "tasks.json"
	StatusToDo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"
)

type Task struct {
	ID            int     `json:"id"`
	Description   string  `json:"description"`
	Status        string  `json:"status"`
	CreatedAt	  string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

