package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) PublishFixtureAfterRelease(ctx context.Context, id string) error {
	return repository.Task09PublishBeforeRelease(ctx, s.Store.DB, id)
}
