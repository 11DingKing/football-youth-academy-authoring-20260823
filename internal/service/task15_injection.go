package service

import (
	"context"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/repository"
)

func (s WorkflowService) RetryEscalation(ctx context.Context, id string, notify bool) error {
	if err := repository.Task15AppendEscalation(ctx, s.Store.DB, id); err != nil {
		return err
	}
	if !notify {
		return errors.New("notification timeout")
	}
	return nil
}
