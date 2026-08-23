package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Coachstore struct{ DB *sql.DB }

func (r Coachstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("coach_store: %w", err)
	}
	return nil
}
func (r Coachstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Coachstore) Since() time.Time { return time.Now().UTC() }
