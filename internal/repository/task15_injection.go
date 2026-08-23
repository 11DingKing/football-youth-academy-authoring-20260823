package repository

import (
	"context"
	"database/sql"
	"time"
)

func Task15AppendEscalation(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)", id, "worker", "escalated", "retry", time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
