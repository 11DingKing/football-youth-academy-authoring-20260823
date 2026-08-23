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

func taskFixtureTestFailedHandlerDoesNotCompleteLease(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestFailedHandlerDoesNotCompleteLease(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	db, s := taskFixtureTestFailedHandlerDoesNotCompleteLease(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "job", Kind: "assessment", OwnerID: "w", State: "queued", Payload: "{}"}, "a", "r")
	gen, err := s.ClaimOperationalJob(ctx, "job", "w", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_ = gen
	boom := errors.New("publish failed")
	err = s.CompleteBeforeHandling(ctx, "job", func(context.Context) error { return boom })
	var done sql.NullString
	db.QueryRow("SELECT completed_at FROM workflow_leases WHERE workflow_id='job'").Scan(&done)
	if !errors.Is(err, boom) || done.Valid {
		t.Fatalf("err=%v completed=%v", err, done.Valid)
	}
}
