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

func taskFixtureTestCapacityErrorIdentitySurvivesLayers(t *testing.T) (*sql.DB, WorkflowService) {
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
func TestCapacityErrorIdentitySurvivesLayers(t *testing.T) {
	_ = errors.Is
	_ = time.Second
	_ = domain.ErrConflict
	_, s := taskFixtureTestCapacityErrorIdentitySurvivesLayers(t)
	ctx := context.Background()
	s.CreateFixturePlan(ctx, "f", "c", 1, "a", "r")
	s.SelectFixturePlayer(ctx, "f", 1, "a", "one")
	err := s.ReserveWithClassification(ctx, "f")
	if !errors.Is(err, domain.ErrCapacity) {
		t.Fatalf("err=%v", err)
	}
}
