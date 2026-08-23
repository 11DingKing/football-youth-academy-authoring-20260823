package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) GraduateWithAudit(ctx context.Context, id string) error {
	return repository.Task03GraduateThenAudit(ctx, s.Store.DB, id)
}
