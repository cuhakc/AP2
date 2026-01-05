# Assignment 2 – Generic Concurrent Web Server (Go)

Agibaev Sultan | SE2439

## How to Run

```bash
go run .
```

Server listens on port `8080`.

## Endpoints

### POST `/tasks`

Submit a new task.

**Request:**

```json
{
  "payload": "some text"
}
```

**Response 201:**

```json
{
  "id": "1"
}
```

- Task initial status: `"PENDING"`
- Task is enqueued for asynchronous processing by worker pool.

### GET `/tasks`

Return all tasks.

**Response 200 example:**

```json
[
  { "id": "1", "status": "DONE" },
  { "id": "2", "status": "IN_PROGRESS" }
]
```

### GET `/tasks/{id}`

Return a single task.

- `200` if task exists
- `404` if not found

Example:

```bash
curl http://localhost:8080/tasks/1
```

### GET `/stats`

Server statistics:

```json
{
  "submitted": 10,
  "completed": 7,
  "in_progress": 1
}
```

## Implementation Notes (for defense)

### 1. Worker Pool Design

- Buffered channel–based queue: `Queue[*Task]` with capacity 100.
- `worker.StartWorkerPool` starts N (>=2) goroutines, each running `workerLoop`.
- Each worker:
  - Receives tasks from the queue.
  - Sets status to `IN_PROGRESS`, simulates work using `time.Sleep`.
  - Sets status to `DONE`.

Workers are stopped via:

- `context.Context` cancellation.
- Closing the queue channel on shutdown.

### 2. Channels & Buffering

- Task queue: `chan *Task` inside `Queue[T]` with buffer size 100.
- Buffering allows the HTTP handler to enqueue quickly without blocking up to 100 tasks.
- Monitor uses `time.Ticker` and a `stop` channel with `select`.

### 3. Mutex Usage

- Generic repository (`Repository[K, V]`):
  - Uses `sync.RWMutex` for concurrent-safe access to `map[K]V`.
  - `Set`, `Get`, and `GetAll` are safe from multiple goroutines.

- Stats (`Stats` struct):
  - Uses `sync.RWMutex` to safely increment and read counters.

### 4. Generics Component

Two generic components are implemented:

1. **Generic Repository**

```go
type Repository[K comparable, V any] struct {
    mu   sync.RWMutex
    data map[K]V
}
```

- Used as `Repository[string, *Task]` for in-memory task storage.

2. **Generic Queue**

```go
type Queue[T any] struct {
    ch chan T
}
```

- Used as `Queue[*Task]` for the worker task queue.

### 5. Background Monitoring Goroutine

- Implemented in `worker.StartMonitor`.
- Uses `time.Ticker` with 5-second interval.
- Periodically counts tasks in each `TaskStatus` by iterating over `repo.GetAll()`.
- Logs: `PENDING`, `IN_PROGRESS`, `DONE`, and total.
- Stopped via a dedicated `stop` channel and `select`.

### 6. Graceful Shutdown

- `main.go` listens for `SIGINT` and `SIGTERM` using `os/signal`.
- Steps on signal:
  1. Call `server.Shutdown(ctx)` to stop accepting new HTTP requests and wait for in-flight ones.
  2. Cancel worker context to stop workers after queue is drained.
  3. Close monitoring goroutine via `monitorStop` channel.
  4. Close the queue to allow workers to exit once tasks are finished.
- Uses a timeout context (`10s`) for HTTP shutdown.

## Example `curl` Usage

Create task:

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"payload":"hello world"}'
```

List tasks:

```bash
curl http://localhost:8080/tasks
```

Get task by ID:

```bash
curl http://localhost:8080/tasks/1
```

Get stats:

```bash
curl http://localhost:8080/stats
```
