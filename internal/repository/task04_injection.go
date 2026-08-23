package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/football-youth-academy/internal/domain"
)

func Task04CloseBeforeDependency(ctx context.Context, db *sql.DB, id string) error {
	if _, err := db.ExecContext(ctx, "UPDATE workflow_items SET state='closed',version=version+1 WHERE id=?", id); err != nil {
		return err
	}
	var pending int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM workflow_relations WHERE parent_id=? AND relation='attendance' AND state<>'complete'", id).Scan(&pending); err != nil {
		return fmt.Errorf("attendance check: %w", err)
	}
	if pending > 0 {
		return domain.ErrInvalidState
	}
	return nil
}
