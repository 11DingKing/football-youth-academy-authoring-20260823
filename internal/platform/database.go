package platform

import (
	"context"
	"database/sql"
	"fmt"
)

func Migrate(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		"PRAGMA foreign_keys = ON",
		"CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS schools(id TEXT PRIMARY KEY, name TEXT NOT NULL, district TEXT NOT NULL, created_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS players(id TEXT PRIMARY KEY, school_id TEXT NOT NULL REFERENCES schools(id), name TEXT NOT NULL, birth_date TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS coaches(id TEXT PRIMARY KEY, name TEXT NOT NULL, accredited_until TEXT NOT NULL, active INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1)",
		"CREATE TABLE IF NOT EXISTS training_sessions(id TEXT PRIMARY KEY, venue TEXT NOT NULL, starts_at TEXT NOT NULL, ends_at TEXT NOT NULL, status TEXT NOT NULL, capacity INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1)",
		"CREATE TABLE IF NOT EXISTS attendance(session_id TEXT NOT NULL REFERENCES training_sessions(id), player_id TEXT NOT NULL REFERENCES players(id), present INTEGER NOT NULL, recorded_at TEXT NOT NULL, PRIMARY KEY(session_id, player_id))",
		"CREATE TABLE IF NOT EXISTS fixtures(id TEXT PRIMARY KEY, opponent TEXT NOT NULL, starts_at TEXT NOT NULL, status TEXT NOT NULL, roster_version INTEGER NOT NULL DEFAULT 1)",
		"CREATE TABLE IF NOT EXISTS fixture_roster(fixture_id TEXT NOT NULL REFERENCES fixtures(id), player_id TEXT NOT NULL REFERENCES players(id), selected_at TEXT NOT NULL, PRIMARY KEY(fixture_id, player_id))",
		"CREATE TABLE IF NOT EXISTS assessments(id TEXT PRIMARY KEY, player_id TEXT NOT NULL REFERENCES players(id), coach_id TEXT NOT NULL REFERENCES coaches(id), score INTEGER NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1, submitted_at TEXT)",
		"CREATE TABLE IF NOT EXISTS safeguarding_cases(id TEXT PRIMARY KEY, player_id TEXT NOT NULL REFERENCES players(id), summary TEXT NOT NULL, status TEXT NOT NULL, owner_id TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS sessions(token_hash TEXT PRIMARY KEY, user_id TEXT NOT NULL, role TEXT NOT NULL, expires_at TEXT NOT NULL, revoked_at TEXT)",
		"CREATE TABLE IF NOT EXISTS idempotency_keys(key TEXT PRIMARY KEY, request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS jobs(id TEXT PRIMARY KEY, kind TEXT NOT NULL, payload TEXT NOT NULL, status TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, available_at TEXT NOT NULL, last_error TEXT)",
		"CREATE TABLE IF NOT EXISTS audit_events(id INTEGER PRIMARY KEY AUTOINCREMENT, actor_id TEXT NOT NULL, object_type TEXT NOT NULL, object_id TEXT NOT NULL, action TEXT NOT NULL, result TEXT NOT NULL, request_id TEXT NOT NULL, occurred_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS workflow_items(id TEXT PRIMARY KEY, kind TEXT NOT NULL, owner_id TEXT NOT NULL, state TEXT NOT NULL, capacity INTEGER NOT NULL DEFAULT 0, used INTEGER NOT NULL DEFAULT 0, version INTEGER NOT NULL DEFAULT 1, payload TEXT NOT NULL, updated_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS workflow_relations(parent_id TEXT NOT NULL REFERENCES workflow_items(id), child_id TEXT NOT NULL REFERENCES workflow_items(id), relation TEXT NOT NULL, state TEXT NOT NULL, PRIMARY KEY(parent_id, child_id, relation))",
		"CREATE TABLE IF NOT EXISTS workflow_events(id INTEGER PRIMARY KEY AUTOINCREMENT, workflow_id TEXT NOT NULL REFERENCES workflow_items(id), actor_id TEXT NOT NULL, action TEXT NOT NULL, request_id TEXT NOT NULL, occurred_at TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS workflow_leases(workflow_id TEXT PRIMARY KEY REFERENCES workflow_items(id), holder TEXT NOT NULL, generation INTEGER NOT NULL, expires_at TEXT NOT NULL, completed_at TEXT)",
		"CREATE INDEX IF NOT EXISTS idx_players_school_status ON players(school_id, status)", "CREATE INDEX IF NOT EXISTS idx_sessions_expiry ON sessions(expires_at)", "CREATE INDEX IF NOT EXISTS idx_jobs_ready ON jobs(status, available_at)",
		"CREATE INDEX IF NOT EXISTS idx_workflow_kind_state ON workflow_items(kind, state)",
		"CREATE INDEX IF NOT EXISTS idx_workflow_relations_state ON workflow_relations(parent_id, relation, state)",
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, stmt := range stmts {
		if _, err = tx.ExecContext(ctx, stmt); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration: %w", err)
		}
	}
	if _, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(1, datetime('now'))"); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
