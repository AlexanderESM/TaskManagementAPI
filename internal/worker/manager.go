package worker

import (
	"context"
	"log/slog"
	"sync"
)

type Job interface {
	Start(ctx context.Context, wg *sync.WaitGroup, log *slog.Logger)
}

type Manager struct {
	log    *slog.Logger
	jobs   []Job
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewManager(log *slog.Logger) *Manager {
	return &Manager{log: log}
}

func (m *Manager) Add(job Job) {
	m.jobs = append(m.jobs, job)
}

func (m *Manager) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	m.cancel = cancel
	for _, job := range m.jobs {
		job.Start(ctx, &m.wg, m.log)
	}
}

func (m *Manager) Stop(_ context.Context) {
	if m.cancel != nil {
		m.cancel()
	}
	m.wg.Wait()
}
