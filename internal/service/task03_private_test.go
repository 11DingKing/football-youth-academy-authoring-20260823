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

func taskFixtureTestGraduationRollsBackWhenAuditFails(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestGraduationRollsBackWhenAuditFails(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	db, s := taskFixtureTestGraduationRollsBackWhenAuditFails(t)
	ctx := context.Background()
	if err := s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "p", Kind: "enrollment", OwnerID: "school", State: "active", Payload: "{}"}, "a", "r"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TABLE workflow_events"); err != nil {
		t.Fatal(err)
	}
	err := s.GraduateWithAudit(ctx, "p")
	item, _ := s.Store.Get(ctx, "p")
	if err == nil || item.State != "active" {
		t.Fatalf("err=%v state=%s", err, item.State)
	}
}
