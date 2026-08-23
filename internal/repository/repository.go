package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"time"
)

type Repositories struct {
	DB       *sql.DB
	Players  *PlayerRepo
	Sessions *sql.DB
	Jobs     *JobRepo
}

func New(db *sql.DB) Repositories {
	return Repositories{DB: db, Players: &PlayerRepo{db}, Sessions: db, Jobs: &JobRepo{db}}
}

type PlayerRepo struct{ db *sql.DB }

func (r *PlayerRepo) Create(ctx context.Context, p domain.Player) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO players(id,school_id,name,birth_date,status,version,created_at) VALUES(?,?,?,?,?,?,?)", p.ID, p.SchoolID, p.Name, p.BirthDate.Format(time.RFC3339Nano), p.Status, p.Version, p.CreatedAt.Format(time.RFC3339Nano))
	return err
}
func (r *PlayerRepo) Get(ctx context.Context, id string) (domain.Player, error) {
	var p domain.Player
	var birth, created string
	err := r.db.QueryRowContext(ctx, "SELECT id,school_id,name,birth_date,status,version,created_at FROM players WHERE id=?", id).Scan(&p.ID, &p.SchoolID, &p.Name, &birth, &p.Status, &p.Version, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.BirthDate, _ = time.Parse(time.RFC3339Nano, birth)
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return p, nil
}
func (r *PlayerRepo) Transition(ctx context.Context, id string, from, to domain.PlayerStatus, version int) error {
	res, err := r.db.ExecContext(ctx, "UPDATE players SET status=?,version=version+1 WHERE id=? AND status=? AND version=?", to, id, from, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}

type JobRepo struct{ db *sql.DB }

func (r *JobRepo) Enqueue(ctx context.Context, id, kind, payload string, at time.Time) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO jobs(id,kind,payload,status,available_at) VALUES(?,?,?,'queued',?)", id, kind, payload, at.Format(time.RFC3339Nano))
	return err
}
func (r *JobRepo) Claim(ctx context.Context) (string, string, string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", err
	}
	defer tx.Rollback()
	var id, kind, payload string
	err = tx.QueryRowContext(ctx, "SELECT id,kind,payload FROM jobs WHERE status='queued' AND available_at<=? ORDER BY available_at LIMIT 1", time.Now().UTC().Format(time.RFC3339Nano)).Scan(&id, &kind, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", domain.ErrNotFound
	}
	if err != nil {
		return "", "", "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET status='running',attempts=attempts+1 WHERE id=?", id); err != nil {
		return "", "", "", err
	}
	if err = tx.Commit(); err != nil {
		return "", "", "", err
	}
	return id, kind, payload, nil
}
func (r *JobRepo) Finish(ctx context.Context, id string, failed error) error {
	if failed == nil {
		_, err := r.db.ExecContext(ctx, "UPDATE jobs SET status='done',last_error=NULL WHERE id=?", id)
		return err
	}
	_, err := r.db.ExecContext(ctx, "UPDATE jobs SET status='failed',last_error=? WHERE id=?", failed.Error(), id)
	return err
}
