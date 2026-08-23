package repository

import (
	"context"
	"database/sql"
	"time"
)

func Task08ApproveDetached(ctx context.Context, db *sql.DB, id string) error {
	select {
	case <-time.After(10 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	_, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='approved',version=version+1 WHERE id=?", id)
	return err
}
