package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"svix_scheduler/scheduler"
	"time"
)

func (w *Worker) executeWebhookTask(ctx context.Context, task scheduler.Task) error {
	fmt.Println("Calling webhook at:" + task.URL)
	return exponentialBackoff(ctx, 5, func() error {
		body, err := json.Marshal(task.Body)
		if err != nil {
			return err
		}
		req, err := http.NewRequest("POST", task.URL, bytes.NewBuffer(body))
		if err != nil {
			return err
		}
		response, err := w.httpClient.Do(req)

		if err != nil {
			return err
		}

		if response.StatusCode >= 400 {
			return fmt.Errorf("unexpected status code: %d", response.StatusCode)
		}

		fmt.Printf("Webhook task %s succeeded\n", task.ID)

		return nil
	})
}

func exponentialBackoff(ctx context.Context, maxAttempts int, fn func() error) error {
	base := time.Second

	for attempt := range maxAttempts {
		err := fn()
		if err == nil {
			return nil
		}

		// Don't retry if context cancelled
		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Last attempt — surface the error
		if attempt == maxAttempts-1 {
			return fmt.Errorf("after %d attempts: %w", maxAttempts, err)
		}

		delay := base << uint(attempt)

		fmt.Printf("Attempt %d failed: %v. Retrying in %v\n", attempt+1, err, delay)

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}
