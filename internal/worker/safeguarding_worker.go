package worker

import (
	"context"
	"time"
)

type SafeguardingWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *SafeguardingWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *SafeguardingWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
