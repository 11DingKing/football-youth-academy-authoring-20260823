package repository

import (
	"context"
	"database/sql"
	"errors"
)

func Task10IdempotentEnrollment(ctx context.Context, db *sql.DB, key, school, player string) (string, error) {
	_ = school
	var cached string
	err := db.QueryRowContext(ctx, "SELECT response_json FROM idempotency_keys WHERE key=?", key).Scan(&cached)
	if err == nil {
		return cached, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO idempotency_keys(key,request_hash,response_json,created_at) VALUES(?,?,?,datetime('now'))", key, player, player); err != nil {
		return "", err
	}
	return player, nil
}
