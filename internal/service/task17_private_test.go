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

func taskFixtureTestPlanningSnapshotsAreIsolated(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestPlanningSnapshotsAreIsolated(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestPlanningSnapshotsAreIsolated(t)
	ctx := context.Background()
	s.CreateFixturePlan(ctx, "f1", "c", 2, "a", "r1")
	s.CreateFixturePlan(ctx, "f2", "c", 2, "a", "r2")
	first, err := s.PlanningSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first[0].ID = "polluted"
	second, err := s.PlanningSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if second[0].ID == "polluted" {
		t.Fatalf("second snapshot shares caller mutation: %+v", second)
	}
}
