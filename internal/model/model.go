package model

import (
	"sync"
	"time"
)

type TaskStatus string

const (
	StatusPending   TaskStatus = "PENDING"
	StatusInProcess TaskStatus = "IN_PROGRESS"
	StatusDone      TaskStatus = "DONE"
)

type Task struct {
	ID        string     `json:"id"`
	Payload   string     `json:"payload,omitempty"`
	Status    TaskStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at,omitempty"`
}

type Stats struct {
	mu         sync.RWMutex
	Submitted  int `json:"submitted"`
	Completed  int `json:"completed"`
	InProgress int `json:"in_progress"`
}

func NewStats() *Stats {
	return &Stats{}
}

func (s *Stats) IncSubmitted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Submitted++
}

func (s *Stats) IncCompleted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Completed++
}

func (s *Stats) IncInProgress() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.InProgress++
}

func (s *Stats) DecInProgress() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.InProgress > 0 {
		s.InProgress--
	}
}

func (s *Stats) Snapshot() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Stats{
		Submitted:  s.Submitted,
		Completed:  s.Completed,
		InProgress: s.InProgress,
	}
}
