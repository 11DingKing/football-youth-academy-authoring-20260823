package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func Task03GraduateThenAudit(ctx context.Context, db *sql.DB, id string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE workflow_items SET state='graduated',version=version+1 WHERE id=?", id); err != nil {
		tx.Rollback()
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)", id, "admin", "graduated", "req", time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("audit graduation: %w", err)
	}
	return nil
}
