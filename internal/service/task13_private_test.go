package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

type task13Sender struct{ calls int }

func (s *task13Sender) Send(context.Context, string) error { s.calls++; return nil }
func TestNotificationIsNotSentBeforeDurableClaim(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	platform.Migrate(context.Background(), db)
	svc := NewWorkflowService(repository.New(db))
	sender := &task13Sender{}
	err := svc.DeliverBeforeClaim(context.Background(), "missing", sender)
	if err == nil || sender.calls != 0 {
		t.Fatalf("err=%v sends=%d", err, sender.calls)
	}
}
