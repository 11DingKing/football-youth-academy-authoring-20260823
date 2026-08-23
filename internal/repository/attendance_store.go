package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Attendancestore struct{ DB *sql.DB }

func (r Attendancestore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("attendance_store: %w", err)
	}
	return nil
}
func (r Attendancestore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Attendancestore) Since() time.Time { return time.Now().UTC() }
