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

func taskFixtureTestLegacyQueuedJobsRemainRecoverable(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestLegacyQueuedJobsRemainRecoverable(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestLegacyQueuedJobsRemainRecoverable(t)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "old", Kind: "assessment_publication", OwnerID: "worker", State: "queued", Payload: "{}"}, "a", "r")
	if err := s.RecoverAfterUpgrade(ctx); err != nil {
		t.Fatal(err)
	}
	item, _ := s.Store.Get(ctx, "old")
	gen, err := s.ClaimOperationalJob(ctx, "old", "w", time.Minute)
	if err != nil || gen == 0 || item.State != "queued" {
		t.Fatalf("state=%s gen=%d err=%v", item.State, gen, err)
	}
}
