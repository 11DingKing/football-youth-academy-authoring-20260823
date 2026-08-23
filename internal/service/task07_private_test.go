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

func taskFixtureTestSafeguardingResolutionRetainsResources(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestSafeguardingResolutionRetainsResources(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestSafeguardingResolutionRetainsResources(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "case", Kind: "safeguarding", OwnerID: "lead", State: "investigating", Capacity: 1, Used: 1, Payload: "{}"}, "a", "r")
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "follow", Kind: "followup", OwnerID: "lead", State: "open", Payload: "{}"}, "a", "r")
	s.Store.AddRelation(ctx, "case", "follow", "wellbeing_followup", "open")
	err := s.ResolveAndReleaseCase(ctx, "case")
	item, _ := s.Store.Get(ctx, "case")
	if !errors.Is(err, domain.ErrInvalidState) || item.State != "investigating" || item.Used != 1 {
		t.Fatalf("err=%v item=%+v", err, item)
	}
}
