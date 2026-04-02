-- +goose Up

CREATE TYPE task_type as ENUM ('hash','webhook');

CREATE TYPE task_status as ENUM ('pending','executing','done','failed','cancelled');

CREATE TABLE tasks (
  id UUID PRIMARY KEY,
  "type" task_type NOT NULL,
  status task_status NOT NULL DEFAULT 'pending',
  data JSON,
  execution_time BIGINT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_pending_tasks ON tasks (id) WHERE status = 'pending';

-- +goose Down

DROP TABLE tasks;

DROP TYPE task_type;

DROP TYPE task_status;
