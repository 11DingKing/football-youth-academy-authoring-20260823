package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ClaimDetachedJob(ctx context.Context, id, holder string) error {
	return repository.Task12ClaimBackground(ctx, s.Store.DB, id, holder)
}
