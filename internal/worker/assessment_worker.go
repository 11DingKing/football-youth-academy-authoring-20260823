package worker

import (
	"context"
	"time"
)

type AssessmentWorker struct {
	Attempts int
	Backoff  time.Duration
}

func (w *AssessmentWorker) Run(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(w.Backoff):
		return nil
	}
}
func (w *AssessmentWorker) Retryable(attempt int) bool { return attempt < w.Attempts }
