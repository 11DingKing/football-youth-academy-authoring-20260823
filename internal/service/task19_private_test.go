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

func taskFixtureTestCancelledAuditExportReleasesRows(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestCancelledAuditExportReleasesRows(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	db, s := taskFixtureTestCancelledAuditExportReleasesRows(t)
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	s.Store.CreateWithEvent(ctx, repository.WorkflowItem{ID: "x", Kind: "audit", OwnerID: "a", State: "open", Payload: "{}"}, "a", "r")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := s.ExportAuditDeadline(cancelled)
	probe, stop := context.WithTimeout(ctx, 30*time.Millisecond)
	defer stop()
	_, writeErr := db.ExecContext(probe, "UPDATE workflow_items SET state='closed' WHERE id='x'")
	if !errors.Is(err, context.Canceled) || writeErr != nil {
		t.Fatalf("export=%v write=%v", err, writeErr)
	}
}
