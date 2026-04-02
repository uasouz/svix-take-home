package scheduler

import (
	"time"

	"github.com/google/uuid"
)

type Scheduler struct {
	persistence TaskPersistence
}

func (s *Scheduler) Schedule(task Task) (uuid.UUID, error) {
	if err := task.Validate(); err != nil {
		return uuid.Nil, err
	}

	if task.ExecutionTime == 0 {
		task.ExecutionTime = time.Now().Unix()
	}

	return s.persistence.CreateTask(task)
}

func (s *Scheduler) ListTasks(options *ListTasksOptions) ([]Task, error) {
	return s.persistence.ListTasks(options)
}

func (s *Scheduler) GetTask(id uuid.UUID) (Task, error) {
	return s.persistence.GetTask(id)
}

func (s *Scheduler) DeleteTask(id uuid.UUID) error {
	_, err := s.persistence.DeleteTask(id)
	return err
}

func NewScheduler(persistence TaskPersistence) (*Scheduler, error) {
	return &Scheduler{
		persistence: persistence,
	}, nil

}
