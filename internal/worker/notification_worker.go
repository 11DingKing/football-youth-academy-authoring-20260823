package worker

import (
	"context"
	"time"
)

type NotificationWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *NotificationWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *NotificationWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
