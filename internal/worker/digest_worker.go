package worker

import (
	"context"
	"time"
)

type DigestWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *DigestWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *DigestWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
