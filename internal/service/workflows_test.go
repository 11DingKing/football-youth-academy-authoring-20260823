package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	_ "github.com/mattn/go-sqlite3"
)

func workflowFixture(t *testing.T) (WorkflowService, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared&_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = platform.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return NewWorkflowService(repository.New(db)), db
}
func TestWorkflowLifecycleAndCapacity(t *testing.T) {
	s, db := workflowFixture(t)
	ctx := context.Background()
	if err := s.CreateTrainingCycle(ctx, "cycle", "coach", 2, "admin", "req"); err != nil {
		t.Fatal(err)
	}
	if err := s.ReserveTrainingPlace(ctx, "cycle", 1, "coach", "r1"); err != nil {
		t.Fatal(err)
	}
	item, err := s.Store.Get(ctx, "cycle")
	if err != nil {
		t.Fatal(err)
	}
	if item.Used != 1 || item.Version != 2 {
		t.Fatalf("item=%+v", item)
	}
	if err = s.ReserveTrainingPlace(ctx, "cycle", item.Version, "coach", "r2"); err != nil {
		t.Fatal(err)
	}
	item, _ = s.Store.Get(ctx, "cycle")
	if err = s.ReserveTrainingPlace(ctx, "cycle", item.Version, "coach", "r3"); !errors.Is(err, domain.ErrCapacity) {
		t.Fatalf("capacity err=%v", err)
	}
	var events int
	if err = db.QueryRow("SELECT count(*) FROM workflow_events WHERE workflow_id='cycle'").Scan(&events); err != nil || events != 3 {
		t.Fatalf("events=%d err=%v", events, err)
	}
}
func TestWorkflowDependenciesAndLease(t *testing.T) {
	s, _ := workflowFixture(t)
	ctx := context.Background()
	if err := s.OpenSafeguarding(ctx, "case", "lead", "admin", "open"); err != nil {
		t.Fatal(err)
	}
	item, _ := s.Store.Get(ctx, "case")
	if err := s.StartSafeguardingInvestigation(ctx, "case", item.Version, "lead", "investigate"); err != nil {
		t.Fatal(err)
	}
	child := repository.WorkflowItem{ID: "followup", Kind: "followup", OwnerID: "lead", State: "open", Payload: "{}"}
	if err := s.Store.CreateWithEvent(ctx, child, "lead", "child"); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.AddRelation(ctx, "case", "followup", "wellbeing_followup", "open"); err != nil {
		t.Fatal(err)
	}
	item, _ = s.Store.Get(ctx, "case")
	if err := s.ResolveSafeguarding(ctx, "case", item.Version, "lead", "resolve"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("resolve err=%v", err)
	}
	generation, err := s.ClaimOperationalJob(ctx, "case", "worker", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.FinishOperationalJob(ctx, "case", "worker", generation); err != nil {
		t.Fatal(err)
	}
}
