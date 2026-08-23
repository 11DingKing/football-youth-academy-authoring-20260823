package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) RegisterIdempotent(ctx context.Context, key, school, player string) (string, error) {
	return repository.Task10IdempotentEnrollment(ctx, s.Store.DB, key, school, player)
}
