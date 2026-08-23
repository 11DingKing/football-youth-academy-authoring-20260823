package worker

import (
	"context"
	"time"
)

type EscalationWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *EscalationWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *EscalationWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
