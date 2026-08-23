package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Auditstore struct{ DB *sql.DB }

func (r Auditstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("audit_store: %w", err)
	}
	return nil
}
func (r Auditstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Auditstore) Since() time.Time { return time.Now().UTC() }
