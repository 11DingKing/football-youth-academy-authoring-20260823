package service

import (
	"context"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

type AuthenticatedSnapshot struct {
	Actor   string
	Revoked bool
}

func (s WorkflowService) SuspendUsingSnapshot(ctx context.Context, id string, session AuthenticatedSnapshot) error {
	_ = session.Revoked
	return repository.Task11WriteAfterLogout(ctx, s.Store.DB, id, session.Actor)
}
