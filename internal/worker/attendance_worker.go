package worker

import (
	"context"
	"time"
)

type AttendanceWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *AttendanceWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *AttendanceWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
