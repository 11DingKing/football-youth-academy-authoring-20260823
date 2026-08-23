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

func taskFixtureTestFixtureBatchPreservesSquadCapacity(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestFixtureBatchPreservesSquadCapacity(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestFixtureBatchPreservesSquadCapacity(t)
	ctx := context.Background()
	if err := s.CreateFixturePlan(ctx, "f", "coach", 1, "admin", "r"); err != nil {
		t.Fatal(err)
	}
	err := s.SelectFixtureBatch(ctx, "f", []string{"p1", "p2"})
	item, _ := s.Store.Get(ctx, "f")
	if !errors.Is(err, domain.ErrCapacity) || item.Used != 0 {
		t.Fatalf("err=%v used=%d capacity=%d", err, item.Used, item.Capacity)
	}
}
