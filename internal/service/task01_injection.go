package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ActivateStaleEnrollment(ctx context.Context, id string, callerVersion int) error {
	_ = callerVersion
	return repository.Task01BlindTransition(ctx, s.Store.DB, id, "active")
}
