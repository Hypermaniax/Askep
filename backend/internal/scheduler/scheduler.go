package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
)

const jobTimeout = 2 * time.Minute

type Job func(ctx context.Context) error

type Scheduler struct {
	cron    *cron.Cron
	enabled bool
	jobs    []Job
}

func New(enabled bool, location *time.Location) *Scheduler {
	if location == nil {
		location = time.Local
	}
	return &Scheduler{
		cron:    cron.New(cron.WithLocation(location)),
		enabled: enabled,
	}
}

func (s *Scheduler) AddDaily(job Job) error {
	if s == nil {
		return errors.New("scheduler nil")
	}
	if job == nil {
		return errors.New("job scheduler wajib diisi")
	}
	if _, err := s.cron.AddFunc("0 0 * * *", func() { s.run(job) }); err != nil {
		return err
	}
	s.jobs = append(s.jobs, job)
	return nil
}

func (s *Scheduler) run(job Job) {
	ctx, cancel := context.WithTimeout(context.Background(), jobTimeout)
	defer cancel()
	if err := job(ctx); err != nil {
		slog.Error("job scheduler gagal", "error", err)
	}
}

func (s *Scheduler) Start() {
	if !s.enabled {
		return
	}
	s.cron.Start()
	for _, job := range s.jobs {
		current := job
		go s.run(current)
	}
}

func (s *Scheduler) Stop(ctx context.Context) error {
	if !s.enabled {
		return nil
	}
	select {
	case <-s.cron.Stop().Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
