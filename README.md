# Svix Take Home

## Project Structure

```
.
├── cmd/scheduler/         # Application entrypoint
│   └── main.go
├── api/                   # HTTP REST API (Echo framework)
│   ├── server.go          # Route definitions and server setup
│   ├── request.go         # Request DTOs
│   └── response.go        # Response wrapper struct
├── scheduler/             # Core scheduling logic
│   ├── scheduler.go       # Task validation and scheduling
│   ├── task.go            # Task and TaskType definitions
│   └── persistence.go     # TaskPersistence interface
├── persistence/           # Database layer
│   ├── connection.go      # PostgreSQL connection setup
│   ├── migrate.go         # Goose migration runner
│   ├── migrations/        # SQL migration files
│   ├── sqlc/              # sqlc query definitions
│   └── postgres/          # sqlc generated code + persistence implementation
├── worker/                # Background task processing
│   ├── worker.go          # Batch fetch loop and parallel execution
│   ├── webhook_task_executor.go  # HTTP POST with exponential backoff
│   └── hash_task_executor.go     # PBKDF2 key derivation
├── docker-compose.yml     # PostgreSQL service
├── sqlc.yaml              # sqlc configuration
├── .env.example           # Environment variable template
└── tests/                 # Hurl integration tests
    └── tasks.hurl
```

## Prerequisites

- Go 1.25+
- Docker & Docker Compose
- [sqlc](https://sqlc.dev) (for regenerating queries)
- [hurl](https://hurl.dev) (for integration tests)

## Getting Started

### 1. Start the database

```sh
docker compose up -d
```

### 2. Configure environment

```sh
cp .env.example .env
```

The defaults match the docker-compose settings:

| Variable      | Default     |
|---------------|-------------|
| `DB_USER`     | `scheduler` |
| `DB_PASSWORD` | `tasking`   |
| `DB_HOST`     | `localhost` |
| `DB_PORT`     | `5432`      |
| `DB_NAME`     | `scheduler` |

### 3. Run the application

```sh
go run cmd/scheduler/main.go
```

The API server starts on port **5942**. Migrations are applied automatically on startup.

## Regenerating sqlc

```sh
sqlc generate
```

## Running Integration Tests

With the application running:

```sh
hurl --test tests/tasks.hurl
```

## Architectural Decisions

### Task queueing

To queue the tasks and allow horizontal scalling without repetition and persisting the task in a external database I decided to use a simpler approach with Postgres Skip Lock. This allow each instance of the service to fetch tasks that are not being processed by other instances avoiding duplicate work.

This strategy is good enough to handle a few thousand task per second. A possible improvement to shis approach of using the database and orchestrator and queue for the tasks is to create sharded spaces on the table with fixed sizes, this could allow us to evenly distribute the tasks as well and with better performance, but this approach is way too complex for the scope of this project.

Alternatively we may use other external services to enable realtime delivery of the messages, but this is also out of the scope of this exercise.
