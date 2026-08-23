package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) SelectFixtureBatch(ctx context.Context, id string, players []string) error {
	item, err := s.Store.Get(ctx, id)
	if err != nil {
		return err
	}
	for range players {
		if err = repository.Task02ReserveFromSnapshot(ctx, s.Store.DB, id, item.Used); err != nil {
			return err
		}
	}
	return nil
}
