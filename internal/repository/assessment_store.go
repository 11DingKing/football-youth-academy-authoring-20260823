package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Assessmentstore struct{ DB *sql.DB }

func (r Assessmentstore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("assessment_store: %w", err)
	}
	return nil
}
func (r Assessmentstore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Assessmentstore) Since() time.Time { return time.Now().UTC() }
