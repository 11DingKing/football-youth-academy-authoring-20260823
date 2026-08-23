package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Migrationstore struct{ DB *sql.DB }

func (r Migrationstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("migration_store: %w", err)
	}
	return nil
}
func (r Migrationstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Migrationstore) Since() time.Time { return time.Now().UTC() }
