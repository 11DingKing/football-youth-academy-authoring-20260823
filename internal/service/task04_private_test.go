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

func taskFixtureTestPendingAttendanceKeepsTrainingOpen(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestPendingAttendanceKeepsTrainingOpen(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestPendingAttendanceKeepsTrainingOpen(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "c", Kind: "cycle", OwnerID: "coach", State: "open", Payload: "{}"}, "a", "r")
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "att", Kind: "attendance", OwnerID: "coach", State: "pending", Payload: "{}"}, "a", "r")
	s.Store.AddRelation(ctx, "c", "att", "attendance", "pending")
	err := s.CloseTrainingWithAttendance(ctx, "c")
	item, _ := s.Store.Get(ctx, "c")
	if !errors.Is(err, domain.ErrInvalidState) || item.State != "open" {
		t.Fatalf("err=%v state=%s", err, item.State)
	}
}
