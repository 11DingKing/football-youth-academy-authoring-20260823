package repository

import (
	"context"
	"database/sql"
)

func Task19LeakRows(ctx context.Context, db *sql.DB) (int, error) {
	rows, err := db.QueryContext(context.Background(), "SELECT id FROM workflow_events")
	if err != nil {
		return 0, err
	}
	count := 0
	for rows.Next() {
		select {
		case <-ctx.Done():
			return count, ctx.Err()
		default:
			count++
		}
	}
	rows.Close()
	return count, rows.Err()
}
