package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/football-youth-academy/internal/domain"
)

func Task16DestroyCapacityIdentity(ctx context.Context, db *sql.DB, id string) error {
	var capacity, used int
	if err := db.QueryRowContext(ctx, "SELECT capacity,used FROM workflow_items WHERE id=?", id).Scan(&capacity, &used); err != nil {
		return err
	}
	if used >= capacity {
		return fmt.Errorf("reservation failed: %v", domain.ErrCapacity)
	}
	_, err := db.ExecContext(ctx, "UPDATE workflow_items SET used=used+1 WHERE id=?", id)
	return err
}
