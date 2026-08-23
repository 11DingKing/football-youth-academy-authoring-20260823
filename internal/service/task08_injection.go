package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ApproveAccreditationDetached(ctx context.Context, id string) error {
	_ = ctx
	return repository.Task08ApproveDetached(context.Background(), s.Store.DB, id)
}
