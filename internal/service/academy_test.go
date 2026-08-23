package service

import (
	"context"
	"database/sql"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"testing"
	"time"
)

func TestRegisterAndActivate(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	if err := platform.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec("INSERT INTO schools(id,name,district,created_at) VALUES('s1','Central','north',datetime('now'))")
	a := NewAcademy(repository.New(db), nil, slog.Default())
	p := domain.Player{ID: "p1", SchoolID: "s1", Name: "Li", BirthDate: time.Now().AddDate(-12, 0, 0), Status: domain.PlayerTrial}
	if err := a.RegisterPlayer(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if err := a.ActivatePlayer(context.Background(), "p1"); err != nil {
		t.Fatal(err)
	}
	got, _ := repository.New(db).Players.Get(context.Background(), "p1")
	if got.Status != domain.PlayerActive {
		t.Fatalf("status=%s", got.Status)
	}
}
