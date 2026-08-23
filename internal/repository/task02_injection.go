package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func Task02ReserveFromSnapshot(ctx context.Context, db *sql.DB, id string, snapshotUsed int) error {
	var capacity int
	if err := db.QueryRowContext(ctx, "SELECT capacity FROM workflow_items WHERE id=?", id).Scan(&capacity); err != nil {
		return err
	}
	if snapshotUsed >= capacity {
		return fmt.Errorf("capacity exhausted")
	}
	_, err := db.ExecContext(ctx, "UPDATE workflow_items SET used=used+1,version=version+1,updated_at=? WHERE id=?", time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
