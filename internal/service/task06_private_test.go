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

func taskFixtureTestStaleSafeguardingClaimConflicts(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestStaleSafeguardingClaimConflicts(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestStaleSafeguardingClaimConflicts(t)
	ctx := context.Background()
	s.OpenSafeguarding(ctx, "case", "lead0", "a", "r")
	if err := s.ClaimSafeguarding(ctx, "case", "lead1", 1); err != nil {
		t.Fatal(err)
	}
	err := s.ClaimSafeguarding(ctx, "case", "lead2", 1)
	item, _ := s.Store.Get(ctx, "case")
	if !errors.Is(err, domain.ErrConflict) || item.OwnerID != "lead1" {
		t.Fatalf("err=%v owner=%s", err, item.OwnerID)
	}
}
