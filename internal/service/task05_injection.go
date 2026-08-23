package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) SubmitAndQueueModeration(ctx context.Context, id string) error {
	return repository.Task05SubmitThenQueue(ctx, s.Store.DB, id)
}
