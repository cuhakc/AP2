package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"Assignment2/internal/model"
	"Assignment2/internal/queue"
	"Assignment2/internal/store"
)

var idCounter uint64

func RegisterHandlers(
	mux *http.ServeMux,
	repo *store.Repository[string, *model.Task],
	q *queue.Queue[*model.Task],
	stats *model.Stats,
) {
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handleCreateTask(w, r, repo, q, stats)
		case http.MethodGet:
			handleListTasks(w, r, repo)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleGetTask(w, r, repo)
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleStats(w, r, stats)
	})
}

type createTaskRequest struct {
	Payload string `json:"payload"`
}

type createTaskResponse struct {
	ID string `json:"id"`
}

func handleCreateTask(
	w http.ResponseWriter,
	r *http.Request,
	repo *store.Repository[string, *model.Task],
	q *queue.Queue[*model.Task],
	stats *model.Stats,
) {
	defer r.Body.Close()
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Payload) == "" {
		http.Error(w, "payload required", http.StatusBadRequest)
		return
	}

	id := strconv.FormatUint(atomic.AddUint64(&idCounter, 1), 10)
	now := time.Now()
	task := &model.Task{
		ID:        id,
		Payload:   req.Payload,
		Status:    model.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	repo.Set(id, task)
	if err := q.Enqueue(task); err != nil {
		log.Printf("failed to enqueue task: %v", err)
		http.Error(w, "failed to enqueue task", http.StatusInternalServerError)
		return
	}

	stats.IncSubmitted()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(createTaskResponse{ID: id})
}

func handleListTasks(
	w http.ResponseWriter,
	_ *http.Request,
	repo *store.Repository[string, *model.Task],
) {
	all := repo.GetAll()
	out := make([]*model.Task, 0, len(all))
	for _, t := range all {
		out = append(out, t)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func handleGetTask(
	w http.ResponseWriter,
	r *http.Request,
	repo *store.Repository[string, *model.Task],
) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	id := parts[0]

	task, ok := repo.Get(id)
	if !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(task)
}

func handleStats(
	w http.ResponseWriter,
	_ *http.Request,
	stats *model.Stats,
) {
	snap := stats.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snap)
}
