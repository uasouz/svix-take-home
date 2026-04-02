package scheduler

import (
	"github.com/google/uuid"
)

type ListTasksOptions struct {
	Status string
	Type   TaskType
}

type TaskPersistence interface {
	CreateTask(task Task) (uuid.UUID, error)
	ListTasks(options *ListTasksOptions) ([]Task, error)
	GetTask(id uuid.UUID) (Task, error)
	DeleteTask(id uuid.UUID) (Task, error)

	//Fetch only tasks that have execution_time <= current time and are ready to be executed and have not been executed yet and are not in progress
	// For postgres we will using skip row with lock
	FetchTaskBatch() ([]Task, error)

	UpdateTaskStatus(id uuid.UUID, status TaskStatus) error
}
