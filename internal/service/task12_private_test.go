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

func taskFixtureTestCancelledJobClaimLeavesNoLease(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestCancelledJobClaimLeavesNoLease(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	db, s := taskFixtureTestCancelledJobClaimLeavesNoLease(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "job", Kind: "publication", OwnerID: "worker", State: "queued", Payload: "{}"}, "a", "r")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	err := s.ClaimDetachedJob(cancelled, "job", "w")
	var n int
	db.QueryRow("SELECT count(*) FROM workflow_leases WHERE workflow_id='job'").Scan(&n)
	if !errors.Is(err, context.Canceled) || n != 0 {
		t.Fatalf("err=%v leases=%d", err, n)
	}
}
