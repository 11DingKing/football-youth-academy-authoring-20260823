package repository

import (
	"context"
	"database/sql"
	"time"
)

func Task13PersistDeliveryClaim(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO workflow_leases(workflow_id,holder,generation,expires_at) VALUES(?,?,1,?)", id, "notify", time.Now().UTC().Add(time.Minute).Format(time.RFC3339Nano))
	return err
}
