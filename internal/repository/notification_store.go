package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Notificationstore struct{ DB *sql.DB }

func (r Notificationstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("notification_store: %w", err)
	}
	return nil
}
func (r Notificationstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Notificationstore) Since() time.Time { return time.Now().UTC() }
