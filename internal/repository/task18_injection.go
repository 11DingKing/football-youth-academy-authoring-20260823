package repository

import (
	"context"
	"database/sql"
)

func Task18RecoverLegacyJobs(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='failed',version=version+1 WHERE kind='assessment_publication' AND state='queued' AND id NOT IN (SELECT workflow_id FROM workflow_leases)")
	return err
}
