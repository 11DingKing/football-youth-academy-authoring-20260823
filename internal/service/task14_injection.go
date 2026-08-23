package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) CompleteBeforeHandling(ctx context.Context, id string, handler func(context.Context) error) error {
	if err := repository.Task14CompleteLease(ctx, s.Store.DB, id); err != nil {
		return err
	}
	return handler(ctx)
}
