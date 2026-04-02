-- name: ListTasks :many
SELECT * FROM tasks
WHERE
  (sqlc.narg('status')::task_status IS NULL OR status = sqlc.narg('status')::task_status)
  AND (sqlc.narg('type')::task_type IS NULL OR "type" = sqlc.narg('type')::task_type);

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1;

-- name: CreateTask :one
INSERT INTO tasks (id, "type", status, data, execution_time)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DeleteTask :one
DELETE FROM tasks WHERE id = $1 RETURNING *;

-- name: FetchTaskBatch :many
UPDATE tasks
SET status = 'executing'
WHERE id in (
    SELECT id
    FROM tasks
    WHERE execution_time <= EXTRACT(EPOCH FROM NOW())
      AND status = 'pending'
    ORDER BY execution_time
    LIMIT 5
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: UpdateTaskStatus :one
UPDATE tasks
SET status = $2
WHERE id = $1
RETURNING *;
