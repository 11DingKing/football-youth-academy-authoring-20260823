package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/football-youth-academy/internal/domain"
)

func Task09PublishBeforeRelease(ctx context.Context, db *sql.DB, id string) error {
	if _, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='published',version=version+1 WHERE id=?", id); err != nil {
		return err
	}
	var pending int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM workflow_relations WHERE parent_id=? AND relation='school_release' AND state<>'complete'", id).Scan(&pending); err != nil {
		return err
	}
	if pending > 0 {
		return domain.ErrInvalidState
	}
	return nil
}
