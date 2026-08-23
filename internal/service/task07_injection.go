package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ResolveAndReleaseCase(ctx context.Context, id string) error {
	return repository.Task07ResolveAndRelease(ctx, s.Store.DB, id)
}
