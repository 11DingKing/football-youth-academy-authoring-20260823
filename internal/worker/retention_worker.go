package worker

import (
	"context"
	"time"
)

type RetentionWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *RetentionWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *RetentionWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
