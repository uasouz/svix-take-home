package scheduler

import (
	"errors"

	"github.com/google/uuid"
)

type TaskType string

const (
	WEBHOOK TaskType = "webhook"
	HASH    TaskType = "hash"
)

type TaskStatus string

const (
	PENDING   TaskStatus = "pending"
	EXECUTING TaskStatus = "executing"
	DONE TaskStatus = "done"
	FAILED    TaskStatus = "failed"
)

type Task struct {
	ID            uuid.UUID `json:"id"`
	Type          TaskType  `json:"type"`
	URL           string    `json:"url"`
	Body          any       `json:"body"`
	Secret        string    `json:"secret"`
	ExecutionTime int64     `json:"execution_time"`
}

func (t *Task) Validate() error {
	switch t.Type {
	case WEBHOOK:
		if t.URL == "" {
			return errors.New("url is required for webhook tasks")
		}
		if t.Body == nil {
			return errors.New("body is required for webhook tasks")
		}
	case HASH:
		if t.Secret == "" {
			return errors.New("secret is required for hash tasks")
		}
	}
	return nil
}
