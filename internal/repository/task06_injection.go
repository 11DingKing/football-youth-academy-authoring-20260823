package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func Task06BlindClaim(ctx context.Context, db *sql.DB, id, owner string) error {
	res, err := db.ExecContext(ctx, "UPDATE workflow_items SET owner_id=?,version=version+1,updated_at=? WHERE id=? AND state IN ('open','investigating')", owner, time.Now().UTC().Format(time.RFC3339Nano), id)
	if err != nil {
		return fmt.Errorf("claim case: %w", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return fmt.Errorf("case unavailable")
	}
	return nil
}
