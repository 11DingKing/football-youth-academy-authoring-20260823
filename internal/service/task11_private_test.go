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

func taskFixtureTestRevokedSessionCannotSuspendPlayer(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestRevokedSessionCannotSuspendPlayer(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestRevokedSessionCannotSuspendPlayer(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "p", Kind: "enrollment", OwnerID: "school", State: "active", Payload: "{}"}, "a", "r")
	err := s.SuspendUsingSnapshot(ctx, "p", AuthenticatedSnapshot{Actor: "coach", Revoked: true})
	item, _ := s.Store.Get(ctx, "p")
	if !errors.Is(err, domain.ErrForbidden) || item.State != "active" {
		t.Fatalf("err=%v state=%s", err, item.State)
	}
}
