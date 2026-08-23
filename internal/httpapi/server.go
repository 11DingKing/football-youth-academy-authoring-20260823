package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/11DingKing/football-youth-academy/internal/auth"
	"github.com/11DingKing/football-youth-academy/internal/domain"
	"github.com/11DingKing/football-youth-academy/internal/service"
	"log/slog"
	"net/http"
	"strings"
)

func New(a *service.Academy, s *auth.SessionService, db *sql.DB, l *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			writeErr(w, 503, err)
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/v1/players", playerHandler(a))
	mux.HandleFunc("/v1/sessions", sessionHandler(s))
	return recoverer(requestID(mux, l))
}
func playerHandler(a *service.Academy) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		var p domain.Player
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeErr(w, 400, err)
			return
		}
		if err := a.RegisterPlayer(r.Context(), p); err != nil {
			writeErr(w, 500, err)
			return
		}
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": p.ID, "status": p.Status})
	}
}
func sessionHandler(s *auth.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var in struct{ UserID, Role string }
			if json.NewDecoder(r.Body).Decode(&in) != nil {
				writeErr(w, 400, errors.New("invalid json"))
				return
			}
			out, err := s.Login(r.Context(), in.UserID, in.Role)
			if err != nil {
				writeErr(w, 500, err)
				return
			}
			_ = json.NewEncoder(w).Encode(out)
			return
		}
		if r.Method == "DELETE" {
			token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if err := s.Logout(r.Context(), token); err != nil {
				writeErr(w, 500, err)
				return
			}
			w.WriteHeader(204)
			return
		}
		w.WriteHeader(405)
	}
}
func writeErr(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code(err), "message": err.Error()})
}
func code(err error) string {
	if errors.Is(err, domain.ErrNotFound) {
		return "NOT_FOUND"
	}
	if errors.Is(err, domain.ErrConflict) {
		return "CONFLICT"
	}
	return "INTERNAL_ERROR"
}
func requestID(next http.Handler, l *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = "generated"
		}
		w.Header().Set("X-Request-ID", id)
		l.Info("request", "id", id, "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				writeErr(w, 500, errors.New("internal panic"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
