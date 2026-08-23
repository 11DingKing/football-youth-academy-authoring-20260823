package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Idempotencystore struct{ DB *sql.DB }

func (r Idempotencystore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("idempotency_store: %w", err)
	}
	return nil
}
func (r Idempotencystore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Idempotencystore) Since() time.Time { return time.Now().UTC() }
