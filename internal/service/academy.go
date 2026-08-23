package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/platform"
	"github.com/11DingKing/football-youth-academy/internal/repository"
	"log/slog"
	"time"
)

type SessionAuth interface {
	Authenticate(context.Context, string) (any, error)
}
type Academy struct {
	repos    repository.Repositories
	sessions interface{}
	logger   *slog.Logger
}

func NewAcademy(repos repository.Repositories, sessions interface{}, logger *slog.Logger) *Academy {
	return &Academy{repos: repos, sessions: sessions, logger: logger}
}
func (a *Academy) RegisterPlayer(ctx context.Context, p domain.Player) error {
	if p.Status == "" {
		p.Status = domain.PlayerTrial
	}
	if p.Version == 0 {
		p.Version = 1
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	return a.repos.Players.Create(ctx, p)
}
func (a *Academy) ActivatePlayer(ctx context.Context, id string) error {
	p, err := a.repos.Players.Get(ctx, id)
	if err != nil {
		return err
	}
	if !domain.CanPlayerTransition(p.Status, domain.PlayerActive) {
		return domain.ErrInvalidState
	}
	return a.repos.Players.Transition(ctx, id, p.Status, domain.PlayerActive, p.Version)
}
func (a *Academy) SuspendPlayer(ctx context.Context, id string) error {
	p, err := a.repos.Players.Get(ctx, id)
	if err != nil {
		return err
	}
	if !domain.CanPlayerTransition(p.Status, domain.PlayerSuspended) {
		return domain.ErrInvalidState
	}
	return a.repos.Players.Transition(ctx, id, p.Status, domain.PlayerSuspended, p.Version)
}
func (a *Academy) RecordAttendance(ctx context.Context, sessionID, playerID string, present bool) error {
	_, err := a.repos.DB.ExecContext(ctx, "INSERT INTO attendance(session_id,player_id,present,recorded_at) VALUES(?,?,?,?) ON CONFLICT(session_id,player_id) DO UPDATE SET present=excluded.present,recorded_at=excluded.recorded_at", sessionID, playerID, present, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
func (a *Academy) SelectRoster(ctx context.Context, fixtureID, playerID string) error {
	return platform.WithTx(ctx, a.repos.DB, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM players WHERE id=?", playerID).Scan(&status); err != nil {
			return err
		}
		if status != string(domain.PlayerActive) {
			return domain.ErrInvalidState
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO fixture_roster(fixture_id,player_id,selected_at) VALUES(?,?,?)", fixtureID, playerID, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}
func (a *Academy) SubmitAssessment(ctx context.Context, id string, score int) error {
	if score < 0 || score > 100 {
		return domain.ErrInvalidState
	}
	_, err := a.repos.DB.ExecContext(ctx, "UPDATE assessments SET score=?,status='submitted',submitted_at=?,version=version+1 WHERE id=? AND status='draft'", score, time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
func (a *Academy) ApproveAssessment(ctx context.Context, id string) error {
	_, err := a.repos.DB.ExecContext(ctx, "UPDATE assessments SET status='approved',version=version+1 WHERE id=? AND status='submitted'", id)
	return err
}
func (a *Academy) OpenSafeguardingCase(ctx context.Context, c domain.SafeguardingCase) error {
	_, err := a.repos.DB.ExecContext(ctx, "INSERT INTO safeguarding_cases(id,player_id,summary,status,owner_id,version,created_at) VALUES(?,?,?,?,?,?,?)", c.ID, c.PlayerID, c.Summary, c.Status, c.OwnerID, c.Version, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
func (a *Academy) EnqueueNotification(ctx context.Context, id string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return a.repos.Jobs.Enqueue(ctx, id, "notification", string(b), time.Now().UTC())
}
func (a *Academy) TransactionalProgression(ctx context.Context, playerID, assessmentID string) error {
	return platform.WithTx(ctx, a.repos.DB, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM assessments WHERE id=?", assessmentID).Scan(&status); err != nil {
			return err
		}
		if status != "approved" {
			return domain.ErrInvalidState
		}
		if _, err := tx.ExecContext(ctx, "UPDATE players SET status='graduated',version=version+1 WHERE id=? AND status='active'", playerID); err != nil {
			return err
		}
		return nil
	})
}
func (a *Academy) Ping(ctx context.Context) error { return a.repos.DB.PingContext(ctx) }
func isCancelled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded)
}
