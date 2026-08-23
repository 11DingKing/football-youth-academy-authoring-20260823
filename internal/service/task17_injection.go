package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) PlanningSnapshot(ctx context.Context) ([]repository.WorkflowItem, error) {
	return repository.Task17SharedSnapshot(ctx, s.Store.DB)
}
