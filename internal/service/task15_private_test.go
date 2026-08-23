package service

import (
	"context"
	"database/sql"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	_ "github.com/mattn/go-sqlite3"
	"testing"
	"time"
)

func taskFixtureTestEscalationRetryDoesNotDuplicateAudit(t *testing.T) (*sql.DB, WorkflowService) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared&_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = platform.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return db, NewWorkflowService(repository.New(db))
}
func TestEscalationRetryDoesNotDuplicateAudit(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	db, s := taskFixtureTestEscalationRetryDoesNotDuplicateAudit(t)
	ctx := context.Background()
	s.OpenSafeguarding(ctx, "case", "lead", "a", "r")
	_ = s.RetryEscalation(ctx, "case", false)
	_ = s.RetryEscalation(ctx, "case", true)
	var n int
	db.QueryRow("SELECT count(*) FROM workflow_events WHERE workflow_id='case' AND action='escalated'").Scan(&n)
	if n != 1 {
		t.Fatalf("escalation audits=%d", n)
	}
}
