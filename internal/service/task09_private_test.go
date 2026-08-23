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

func taskFixtureTestFixturePublicationRequiresSchoolRelease(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestFixturePublicationRequiresSchoolRelease(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestFixturePublicationRequiresSchoolRelease(t)
	ctx := context.Background()
	s.CreateFixturePlan(ctx, "f", "coach", 20, "a", "r")
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "release", Kind: "release", OwnerID: "school", State: "withdrawn", Payload: "{}"}, "a", "r")
	s.Store.AddRelation(ctx, "f", "release", "school_release", "withdrawn")
	err := s.PublishFixtureAfterRelease(ctx, "f")
	item, _ := s.Store.Get(ctx, "f")
	if !errors.Is(err, domain.ErrInvalidState) || item.State != "draft" {
		t.Fatalf("err=%v state=%s", err, item.State)
	}
}
