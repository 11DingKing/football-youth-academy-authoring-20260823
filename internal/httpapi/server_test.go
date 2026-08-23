package httpapi

import (
	"context"
	"database/sql"
	"github.com/11DingKing/football-youth-academy/internal/auth"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	"github.com/11DingKing/football-youth-academy/internal/service"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	_ = platform.Migrate(context.Background(), db)
	a := service.NewAcademy(repository.New(db), nil, slog.Default())
	h := New(a, auth.NewSessionService(db), db, slog.Default())
	r := httptest.NewRecorder()
	q := httptest.NewRequest("GET", "/healthz", nil)
	h.ServeHTTP(r, q)
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
}
