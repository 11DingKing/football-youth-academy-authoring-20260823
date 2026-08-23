package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Reportstore struct{ DB *sql.DB }

func (r Reportstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("report_store: %w", err)
	}
	return nil
}
func (r Reportstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Reportstore) Since() time.Time { return time.Now().UTC() }
