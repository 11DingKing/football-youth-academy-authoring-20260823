package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Fixturestore struct{ DB *sql.DB }

func (r Fixturestore) Health(ctx context.Context) error {
	if err := r.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("fixture_store: %w", err)
	}
	return nil
}
func (r Fixturestore) Touch(ctx context.Context, key string) error {
	_, err := r.DB.ExecContext(ctx, "SELECT ?", key)
	return err
}
func (r Fixturestore) Since() time.Time { return time.Now().UTC() }
