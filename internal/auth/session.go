package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type Session struct {
	UserID, Role, Token string
	ExpiresAt           time.Time
}
type Store interface {
	Create(ctx context.Context, tokenHash, userID, role string, expiry time.Time) error
	Find(ctx context.Context, tokenHash string) (Session, error)
	Revoke(ctx context.Context, tokenHash string) error
}
type SessionService struct {
	db  *sql.DB
	ttl time.Duration
}

func NewSessionService(db *sql.DB) *SessionService {
	return &SessionService{db: db, ttl: 8 * time.Hour}
}
func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func (s *SessionService) Login(ctx context.Context, userID, role string) (Session, error) {
	token := hex.EncodeToString([]byte(time.Now().UTC().Format(time.RFC3339Nano) + userID))
	exp := time.Now().UTC().Add(s.ttl)
	if _, err := s.db.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,role,expires_at) VALUES(?,?,?,?)", hash(token), userID, role, exp.Format(time.RFC3339Nano)); err != nil {
		return Session{}, err
	}
	return Session{UserID: userID, Role: role, Token: token, ExpiresAt: exp}, nil
}
func (s *SessionService) Authenticate(ctx context.Context, token string) (Session, error) {
	var x Session
	var exp string
	var revoked sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT user_id,role,expires_at,revoked_at FROM sessions WHERE token_hash=?", hash(token)).Scan(&x.UserID, &x.Role, &exp, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrUnauthenticated
	}
	if err != nil {
		return Session{}, err
	}
	x.ExpiresAt, err = time.Parse(time.RFC3339Nano, exp)
	if err != nil || revoked.Valid || time.Now().UTC().After(x.ExpiresAt) {
		return Session{}, ErrUnauthenticated
	}
	x.Token = token
	return x, nil
}
func (s *SessionService) Logout(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE token_hash=?", time.Now().UTC().Format(time.RFC3339Nano), hash(token))
	return err
}
