package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) CloseTrainingWithAttendance(ctx context.Context, id string) error {
	return repository.Task04CloseBeforeDependency(ctx, s.Store.DB, id)
}
