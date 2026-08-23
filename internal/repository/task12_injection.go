package repository

import (
	"context"
	"database/sql"
	"time"
)

func Task12ClaimBackground(ctx context.Context, db *sql.DB, id, holder string) error {
	_ = ctx
	_, err := db.ExecContext(context.Background(), "INSERT INTO workflow_leases(workflow_id,holder,generation,expires_at) VALUES(?,?,1,?)", id, holder, time.Now().UTC().Add(time.Minute).Format(time.RFC3339Nano))
	return err
}
