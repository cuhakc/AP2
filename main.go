package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Assignment2/internal/api"
	"Assignment2/internal/model"
	"Assignment2/internal/queue"
	"Assignment2/internal/store"
	"Assignment2/internal/worker"
)

func main() {
	taskRepo := store.NewRepository[string, *model.Task]()

	stats := model.NewStats()

	taskQueue := queue.NewQueue[*model.Task](100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	workerCount := 2
	worker.StartWorkerPool(ctx, workerCount, taskQueue, taskRepo, stats)

	monitorStop := make(chan struct{})
	go worker.StartMonitor(taskRepo, monitorStop, 5*time.Second)

	mux := http.NewServeMux()
	api.RegisterHandlers(mux, taskRepo, taskQueue, stats)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	idleConnsClosed := make(chan struct{})

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		log.Printf("Received signal: %v, starting graceful shutdown", sig)

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server Shutdown: %v", err)
		}

		cancel()
		close(monitorStop)
		taskQueue.Close()
		close(idleConnsClosed)
	}()

	log.Println("Server listening on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("ListenAndServe error: %v", err)
	}

	<-idleConnsClosed
	log.Println("Server stopped gracefully")
}
