package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/football-youth-academy/internal/domain"
)

func Task07ResolveAndRelease(ctx context.Context, db *sql.DB, id string) error {
	if _, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='resolved',used=0,version=version+1 WHERE id=?", id); err != nil {
		return err
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM workflow_relations WHERE parent_id=? AND relation='wellbeing_followup' AND state<>'complete'", id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return domain.ErrInvalidState
	}
	return nil
}
