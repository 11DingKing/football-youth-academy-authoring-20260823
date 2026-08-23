package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ClaimSafeguarding(ctx context.Context, id, owner string, version int) error {
	_ = version
	return repository.Task06BlindClaim(ctx, s.Store.DB, id, owner)
}
