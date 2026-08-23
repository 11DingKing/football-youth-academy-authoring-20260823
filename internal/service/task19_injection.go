package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) ExportAuditDeadline(ctx context.Context) (int, error) {
	return repository.Task19LeakRows(ctx, s.Store.DB)
}
