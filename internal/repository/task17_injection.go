package repository

import (
	"context"
	"database/sql"
)

var task17Cache []WorkflowItem

func Task17SharedSnapshot(ctx context.Context, db *sql.DB) ([]WorkflowItem, error) {
	if task17Cache != nil {
		return task17Cache, nil
	}
	store := WorkflowStore{DB: db}
	items, err := store.Snapshot(ctx, "fixture", "draft")
	if err != nil {
		return nil, err
	}
	task17Cache = items
	return task17Cache, nil
}
