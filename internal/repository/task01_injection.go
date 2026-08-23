package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func Task01BlindTransition(ctx context.Context, db *sql.DB, id, to string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "UPDATE workflow_items SET state=?,version=version+1,updated_at=? WHERE id=?", to, time.Now().UTC().Format(time.RFC3339Nano), id); err != nil {
		return fmt.Errorf("blind transition: %w", err)
	}
	return tx.Commit()
}
