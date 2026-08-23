package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Safeguardingstore struct{ DB *sql.DB }

func (r Safeguardingstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("safeguarding_store: %w", err)
	}
	return nil
}
func (r Safeguardingstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Safeguardingstore) Since() time.Time { return time.Now().UTC() }
