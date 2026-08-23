package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) RecoverAfterUpgrade(ctx context.Context) error {
	return repository.Task18RecoverLegacyJobs(ctx, s.Store.DB)
}
