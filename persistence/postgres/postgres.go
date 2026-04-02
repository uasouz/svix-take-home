package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sqlc-dev/pqtype"

	"svix_scheduler/scheduler"
)

type PostgresTaskPersistence struct {
	db      *sql.DB
	queries *Queries
}

func NewPostgresPersistence(db *sql.DB) *PostgresTaskPersistence {
	return &PostgresTaskPersistence{
		db:      db,
		queries: New(db),
	}
}

func (p *PostgresTaskPersistence) CreateTask(task scheduler.Task) (uuid.UUID, error) {
	data := map[string]any{}

	switch task.Type {
	case scheduler.HASH:
		data["secret"] = task.Secret
	case scheduler.WEBHOOK:
		data["url"] = task.URL
		data["body"] = task.Body
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return uuid.Nil, err
	}

	id := uuid.New()

	_, err = p.queries.CreateTask(context.Background(), CreateTaskParams{
		ID:     id,
		Type:   taskTypeToPg(task.Type),
		Status: TaskStatusPending,
		Data:   pqtype.NullRawMessage{RawMessage: jsonData, Valid: true},
	})
	if err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

func (p *PostgresTaskPersistence) ListTasks(options *scheduler.ListTasksOptions) ([]scheduler.Task, error) {
	params := ListTasksParams{}

	if options != nil {
		if options.Status != "" {
			params.Status = NullTaskStatus{
				TaskStatus: TaskStatus(options.Status),
				Valid:      true,
			}
		}
		params.Type = NullTaskType{TaskType: TaskType(options.Type), Valid: true}
	}

	rows, err := p.queries.ListTasks(context.Background(), params)
	if err != nil {
		return nil, err
	}

	tasks := make([]scheduler.Task, len(rows))
	for i, row := range rows {
		tasks[i] = pgTaskToSchedulerTask(row)
	}
	return tasks, nil
}

func (p *PostgresTaskPersistence) GetTask(id uuid.UUID) (scheduler.Task, error) {
	row, err := p.queries.GetTask(context.Background(), id)
	if err != nil {
		return scheduler.Task{}, err
	}
	return pgTaskToSchedulerTask(row), nil
}

func (p *PostgresTaskPersistence) DeleteTask(id uuid.UUID) (scheduler.Task, error) {
	row, err := p.queries.DeleteTask(context.Background(), id)
	if err != nil {
		return scheduler.Task{}, err
	}
	return pgTaskToSchedulerTask(row), nil
}

func (p *PostgresTaskPersistence) FetchTaskBatch() ([]scheduler.Task, error) {
	tx, err := p.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	qtx := p.queries.WithTx(tx)

	rows, err := qtx.FetchTaskBatch(context.Background())
	if err != nil {
		return nil, err
	}

	tasks := make([]scheduler.Task, len(rows))

	for i, row := range rows {
		tasks[i] = pgTaskToSchedulerTask(row)
	}

	return tasks, tx.Commit()
}

func (p *PostgresTaskPersistence) UpdateTaskStatus(id uuid.UUID, status scheduler.TaskStatus) error {
	_, err := p.queries.UpdateTaskStatus(context.Background(), UpdateTaskStatusParams{ID: id, Status: TaskStatus(status)})
	return err
}

// Conversion helpers

func uuidToPgtype(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func pgtypeToUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

func taskTypeToPg(t scheduler.TaskType) TaskType {
	switch t {
	case scheduler.WEBHOOK:
		return TaskTypeWebhook
	case scheduler.HASH:
		return TaskTypeHash
	default:
		return TaskTypeWebhook
	}
}

func pgTaskTypeToScheduler(t NullTaskType) scheduler.TaskType {
	if !t.Valid {
		return scheduler.WEBHOOK
	}
	switch t.TaskType {
	case TaskTypeHash:
		return scheduler.HASH
	case TaskTypeWebhook:
		return scheduler.WEBHOOK
	default:
		return scheduler.WEBHOOK
	}
}

func pgTaskToSchedulerTask(row Task) scheduler.Task {
	task := scheduler.Task{
		ID:            row.ID,
		Type:          scheduler.TaskType(row.Type),
		ExecutionTime: row.ExecutionTime,
	}

	data := map[string]any{}

	if row.Data.Valid {
		err := json.Unmarshal(row.Data.RawMessage, &data)
		if err != nil {
			return task
		}

		switch task.Type {
		case scheduler.WEBHOOK:
			task.Body = data["body"]
			task.URL = data["url"].(string)
		case scheduler.HASH:
		task.Secret = data["secret"].(string)
		}

	}

	return task
}
