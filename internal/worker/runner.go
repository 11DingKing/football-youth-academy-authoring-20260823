package worker

import (
	"context"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	"log/slog"
	"time"
)

type Handler interface{ Ping(context.Context) error }
type Runner struct {
	logger   *slog.Logger
	jobs     *repository.JobRepo
	handler  Handler
	interval time.Duration
}

func NewRunner(l *slog.Logger, j *repository.JobRepo, h Handler) *Runner {
	return &Runner{logger: l, jobs: j, handler: h, interval: 100 * time.Millisecond}
}
func (r *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.step(ctx)
		}
	}
}
func (r *Runner) step(ctx context.Context) {
	id, kind, payload, err := r.jobs.Claim(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return
	}
	if err != nil {
		return
	}
	_ = kind
	_ = payload
	err = r.handler.Ping(ctx)
	_ = r.jobs.Finish(ctx, id, err)
}
