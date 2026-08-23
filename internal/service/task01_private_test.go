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

func taskFixtureTestStaleEnrollmentActivationIsRejected(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestStaleEnrollmentActivationIsRejected(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestStaleEnrollmentActivationIsRejected(t)
	ctx := context.Background()
	if err := s.OpenPlayerEnrollment(ctx, "p", "school", "admin", "r"); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.TransitionWithEvent(ctx, "p", "trial", "suspended", 1, "lead", "new"); err != nil {
		t.Fatal(err)
	}
	err := s.ActivateStaleEnrollment(ctx, "p", 1)
	if !errors.Is(err, domain.ErrConflict) {
		item, _ := s.Store.Get(ctx, "p")
		t.Fatalf("stale activation err=%v state=%s", err, item.State)
	}
}
