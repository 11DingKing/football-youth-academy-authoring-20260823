package platform

import (
	"context"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

func TestMigrationsRestart(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err = Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table'").Scan(&n); err != nil || n < 10 {
		t.Fatalf("tables=%d err=%v", n, err)
	}
}
