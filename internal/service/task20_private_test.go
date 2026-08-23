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

func taskFixtureTestReconciliationStopsBeforeReturning(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestReconciliationStopsBeforeReturning(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestReconciliationStopsBeforeReturning(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "cycle", Kind: "training", OwnerID: "coach", State: "open", Payload: "{}"}, "a", "r")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	err := s.ReconcileDetached(cancelled, "cycle")
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	item, _ := s.Store.Get(ctx, "cycle")
	if item.State != "open" {
		t.Fatalf("state changed after shutdown: %s", item.State)
	}
}
