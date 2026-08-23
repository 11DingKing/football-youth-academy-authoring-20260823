package repository

import (
	"context"
	"database/sql"
	"time"
)

func Task14CompleteLease(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "UPDATE workflow_leases SET completed_at=? WHERE workflow_id=?", time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
