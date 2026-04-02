package worker

import (
	"context"
	"fmt"
	"net/http"
	"svix_scheduler/scheduler"
	"sync"
	"time"
)

type Worker struct {
	taskPersistence scheduler.TaskPersistence
	wg              sync.WaitGroup

	// Webhook Task Executor
	httpClient *http.Client

	// Hash

}

func NewWorker(taskPersistence scheduler.TaskPersistence) *Worker {
	return &Worker{taskPersistence: taskPersistence, httpClient: &http.Client{}}
}

// Start worker and begin processing tasks.
// Fetches immediately when tasks are available, waits 10s on empty batches or errors.
func (w *Worker) Run() {
	for {
		tasks, err := w.taskPersistence.FetchTaskBatch()
		if err != nil || len(tasks) == 0 {
			time.Sleep(10 * time.Second)
			continue
		}
		fmt.Printf("Fetched tasks count: %d\n", len(tasks))

		sem := make(chan struct{}, 5)
		for _, task := range tasks {
			w.wg.Add(1)
			sem <- struct{}{}
			go func(t scheduler.Task) {
				defer func() { <-sem }()
				err := w.processTask(t)
				if err != nil {
					// Log error and mark task as failed
					fmt.Printf("task %s (Type %s) failed: %v\n", t.ID, t.Type, err)
					w.taskPersistence.UpdateTaskStatus(t.ID, scheduler.FAILED)
					return
				}
				w.taskPersistence.UpdateTaskStatus(t.ID, scheduler.DONE)
			}(task)
		}

		w.wg.Wait()
	}
}

func (w *Worker) processTask(task scheduler.Task) error {
	defer w.wg.Done()

	switch task.Type {
	case scheduler.HASH:
		return w.executeHashTask(context.Background(), task)
	case scheduler.WEBHOOK:
		return w.executeWebhookTask(context.Background(), task)
	}
	return nil
}
