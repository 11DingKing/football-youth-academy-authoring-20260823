package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Sessionstore struct{ DB *sql.DB }

func (r Sessionstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("session_store: %w", err)
	}
	return nil
}
func (r Sessionstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Sessionstore) Since() time.Time { return time.Now().UTC() }
