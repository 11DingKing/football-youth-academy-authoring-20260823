package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func Task05SubmitThenQueue(ctx context.Context, db *sql.DB, id string) error {
	if _, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='submitted',version=version+1 WHERE id=?", id); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO jobs(id,kind,payload,status,available_at) VALUES(?,?,?,'queued',?)", "moderate-"+id, "moderation", id, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("queue moderation: %w", err)
	}
	return nil
}
