package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ReconcileDetached(ctx context.Context, id string) error {
	go repository.Task20DetachedWrite(context.Background(), s.Store.DB, id)
	<-ctx.Done()
	return ctx.Err()
}
