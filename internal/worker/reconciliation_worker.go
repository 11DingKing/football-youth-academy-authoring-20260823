package worker

import (
	"context"
	"time"
)

type ReconciliationWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *ReconciliationWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *ReconciliationWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
