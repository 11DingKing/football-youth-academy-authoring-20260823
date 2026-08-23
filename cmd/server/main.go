package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/11DingKing/football-youth-academy/internal/auth"
	"github.com/11DingKing/football-youth-academy/internal/config"
	"github.com/11DingKing/football-youth-academy/internal/httpapi"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	"github.com/11DingKing/football-youth-academy/internal/service"
	"github.com/11DingKing/football-youth-academy/internal/worker"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	cfg := config.Load(os.Getenv)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	db, err := sql.Open("sqlite3", cfg.DatabaseDSN)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := platform.Migrate(ctx, db); err != nil {
		logger.Error("migrate", "error", err)
		os.Exit(1)
	}
	repos := repository.New(db)
	sessions := auth.NewSessionService(repos.Sessions)
	academy := service.NewAcademy(repos, sessions, logger)
	jobs := worker.NewRunner(logger, repos.Jobs, academy)
	go jobs.Run(ctx)
	srv := &http.Server{Addr: cfg.Address, Handler: httpapi.New(academy, sessions, db, logger), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	logger.Info("server started", "address", cfg.Address)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server", "error", err)
		os.Exit(1)
	}
}
