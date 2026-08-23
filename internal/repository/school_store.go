package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Schoolstore struct{ DB *sql.DB }

func (r Schoolstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("school_store: %w", err)
	}
	return nil
}
func (r Schoolstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Schoolstore) Since() time.Time { return time.Now().UTC() }
