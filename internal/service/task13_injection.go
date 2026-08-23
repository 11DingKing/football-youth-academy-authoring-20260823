package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

type Task13Sender interface {
	Send(context.Context, string) error
}

func (s WorkflowService) DeliverBeforeClaim(ctx context.Context, id string, sender Task13Sender) error {
	if err := sender.Send(ctx, id); err != nil {
		return err
	}
	return repository.Task13PersistDeliveryClaim(ctx, s.Store.DB, id)
}
