package service

import (
	"context"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ReserveWithClassification(ctx context.Context, id string) error {
	err := repository.Task16DestroyCapacityIdentity(ctx, s.Store.DB, id)
	if errors.Is(err, domain.ErrCapacity) {
		return domain.ErrCapacity
	}
	if err != nil {
		return errors.New("internal reservation error")
	}
	return nil
}
