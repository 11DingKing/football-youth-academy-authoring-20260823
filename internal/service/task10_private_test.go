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

func taskFixtureTestIdempotencyIsScopedToSchool(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestIdempotencyIsScopedToSchool(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestIdempotencyIsScopedToSchool(t)
	ctx := context.Background()
	one, err := s.RegisterIdempotent(ctx, "req", "school-a", "player-a")
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.RegisterIdempotent(ctx, "req", "school-b", "player-b")
	if err != nil {
		t.Fatal(err)
	}
	if one == two || two != "player-b" {
		t.Fatalf("first=%s second=%s", one, two)
	}
}
