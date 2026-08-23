package repository

import (
	"context"
	"database/sql"
)

func Task11WriteAfterLogout(ctx context.Context, db *sql.DB, id, actor string) error {
	_ = actor
	_, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='suspended',version=version+1 WHERE id=?", id)
	return err
}
