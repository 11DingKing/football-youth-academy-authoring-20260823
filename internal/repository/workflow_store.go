package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/11DingKing/football-youth-academy/internal/domain"
)

type WorkflowItem struct {
	ID, Kind, OwnerID, State, Payload string
	Capacity, Used, Version           int
	UpdatedAt                         time.Time
}

type WorkflowStore struct{ DB *sql.DB }

func (s WorkflowStore) CreateWithEvent(ctx context.Context, item WorkflowItem, actor, requestID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin workflow create: %w", err)
	}
	defer tx.Rollback()
	if item.Version == 0 {
		item.Version = 1
	}
	item.UpdatedAt = time.Now().UTC()
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_items(id,kind,owner_id,state,capacity,used,version,payload,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`, item.ID, item.Kind, item.OwnerID, item.State, item.Capacity, item.Used, item.Version, item.Payload, item.UpdatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert workflow: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)`, item.ID, actor, "created", requestID, item.UpdatedAt.Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("insert workflow event: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit workflow create: %w", err)
	}
	return nil
}

func (s WorkflowStore) Get(ctx context.Context, id string) (WorkflowItem, error) {
	var item WorkflowItem
	var updated string
	err := s.DB.QueryRowContext(ctx, `SELECT id,kind,owner_id,state,capacity,used,version,payload,updated_at FROM workflow_items WHERE id=?`, id).Scan(&item.ID, &item.Kind, &item.OwnerID, &item.State, &item.Capacity, &item.Used, &item.Version, &item.Payload, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return item, domain.ErrNotFound
	}
	if err != nil {
		return item, fmt.Errorf("get workflow: %w", err)
	}
	item.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return item, fmt.Errorf("parse workflow update: %w", err)
	}
	return item, nil
}

func (s WorkflowStore) TransitionWithEvent(ctx context.Context, id, from, to string, version int, actor, requestID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transition: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE workflow_items SET state=?,version=version+1,updated_at=? WHERE id=? AND state=? AND version=?`, to, time.Now().UTC().Format(time.RFC3339Nano), id, from, version)
	if err != nil {
		return fmt.Errorf("transition workflow: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("transition rows: %w", err)
	}
	if n != 1 {
		return domain.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)`, id, actor, "transition:"+from+":"+to, requestID, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("transition event: %w", err)
	}
	return tx.Commit()
}

func (s WorkflowStore) AddRelation(ctx context.Context, parent, child, relation, state string) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO workflow_relations(parent_id,child_id,relation,state) VALUES(?,?,?,?)`, parent, child, relation, state)
	if err != nil {
		return fmt.Errorf("add relation: %w", err)
	}
	return nil
}

func (s WorkflowStore) TransitionAfterDependencies(ctx context.Context, id, from, to, relation string, version int, actor, requestID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pending int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM workflow_relations WHERE parent_id=? AND relation=? AND state<>'complete'`, id, relation).Scan(&pending); err != nil {
		return fmt.Errorf("count dependencies: %w", err)
	}
	if pending > 0 {
		return domain.ErrInvalidState
	}
	res, err := tx.ExecContext(ctx, `UPDATE workflow_items SET state=?,version=version+1,updated_at=? WHERE id=? AND state=? AND version=?`, to, time.Now().UTC().Format(time.RFC3339Nano), id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)`, id, actor, "dependencies-complete:"+to, requestID, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s WorkflowStore) Reserve(ctx context.Context, id string, amount, version int, actor, requestID string) error {
	if amount <= 0 {
		return domain.ErrInvalidState
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE workflow_items SET used=used+?,version=version+1,updated_at=? WHERE id=? AND version=? AND used+?<=capacity`, amount, time.Now().UTC().Format(time.RFC3339Nano), id, version, amount)
	if err != nil {
		return fmt.Errorf("reserve workflow capacity: %w", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrCapacity
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO workflow_events(workflow_id,actor_id,action,request_id,occurred_at) VALUES(?,?,?,?,?)`, id, actor, "reserved", requestID, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s WorkflowStore) ClaimLease(ctx context.Context, id, holder string, ttl time.Duration) (int, error) {
	if ttl <= 0 {
		return 0, domain.ErrInvalidState
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	var generation int
	var expiry string
	err = tx.QueryRowContext(ctx, `SELECT generation,expires_at FROM workflow_leases WHERE workflow_id=?`, id).Scan(&generation, &expiry)
	if errors.Is(err, sql.ErrNoRows) {
		generation = 1
		_, err = tx.ExecContext(ctx, `INSERT INTO workflow_leases(workflow_id,holder,generation,expires_at) VALUES(?,?,?,?)`, id, holder, generation, now.Add(ttl).Format(time.RFC3339Nano))
	} else if err == nil {
		expires, _ := time.Parse(time.RFC3339Nano, expiry)
		if expires.After(now) {
			return 0, domain.ErrConflict
		}
		generation++
		_, err = tx.ExecContext(ctx, `UPDATE workflow_leases SET holder=?,generation=?,expires_at=?,completed_at=NULL WHERE workflow_id=?`, holder, generation, now.Add(ttl).Format(time.RFC3339Nano), id)
	}
	if err != nil {
		return 0, fmt.Errorf("claim lease: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return generation, nil
}

func (s WorkflowStore) CompleteLease(ctx context.Context, id, holder string, generation int) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE workflow_leases SET completed_at=? WHERE workflow_id=? AND holder=? AND generation=? AND completed_at IS NULL`, time.Now().UTC().Format(time.RFC3339Nano), id, holder, generation)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (s WorkflowStore) Snapshot(ctx context.Context, kind, state string) ([]WorkflowItem, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id,kind,owner_id,state,capacity,used,version,payload,updated_at FROM workflow_items WHERE kind=? AND state=? ORDER BY updated_at,id`, kind, state)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]WorkflowItem, 0)
	for rows.Next() {
		var item WorkflowItem
		var updated string
		if err = rows.Scan(&item.ID, &item.Kind, &item.OwnerID, &item.State, &item.Capacity, &item.Used, &item.Version, &item.Payload, &updated); err != nil {
			return nil, err
		}
		item.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return append([]WorkflowItem(nil), items...), nil
}
