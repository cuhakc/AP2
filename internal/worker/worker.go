package worker

import (
	"context"
	"log"
	"time"

	"Assignment2/internal/model"
	"Assignment2/internal/queue"
	"Assignment2/internal/store"
)

func StartWorkerPool(
	ctx context.Context,
	n int,
	q *queue.Queue[*model.Task],
	repo *store.Repository[string, *model.Task],
	stats *model.Stats,
) {
	for i := 0; i < n; i++ {
		go workerLoop(ctx, i, q, repo, stats)
	}
}

func workerLoop(
	ctx context.Context,
	id int,
	q *queue.Queue[*model.Task],
	repo *store.Repository[string, *model.Task],
	stats *model.Stats,
) {
	log.Printf("Worker %d started", id)
	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d stopping (context cancelled)", id)
			return
		case task, ok := <-q.Chan():
			if !ok {
				log.Printf("Worker %d: queue closed, exiting", id)
				return
			}

			task.Status = model.StatusInProcess
			task.UpdatedAt = time.Now()
			repo.Set(task.ID, task)
			stats.IncInProgress()

			log.Printf("Worker %d processing task %s", id, task.ID)
			time.Sleep(2 * time.Second)

			task.Status = model.StatusDone
			task.UpdatedAt = time.Now()
			repo.Set(task.ID, task)

			stats.IncCompleted()
			stats.DecInProgress()
			log.Printf("Worker %d finished task %s", id, task.ID)
		}
	}
}

func StartMonitor(
	repo *store.Repository[string, *model.Task],
	stop <-chan struct{},
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Monitor started")
	for {
		select {
		case <-stop:
			log.Println("Monitor stopping")
			return
		case <-ticker.C:
			tasks := repo.GetAll()
			var pending, inProgress, done int
			for _, t := range tasks {
				switch t.Status {
				case model.StatusPending:
					pending++
				case model.StatusInProcess:
					inProgress++
				case model.StatusDone:
					done++
				}
			}
			log.Printf("Monitor: PENDING=%d, IN_PROGRESS=%d, DONE=%d (total=%d)",
				pending, inProgress, done, len(tasks))
		}
	}
}
