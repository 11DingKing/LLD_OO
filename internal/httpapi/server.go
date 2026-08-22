package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/11DingKing/LLD_OO/internal/auth"
	"github.com/11DingKing/LLD_OO/internal/config"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/dispatch"
	"github.com/11DingKing/LLD_OO/internal/model"
	"github.com/11DingKing/LLD_OO/internal/telemetry"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	store     *db.Store
	cfg       config.Config
	auth      *auth.Service
	dispatch  *dispatch.Service
	telemetry *telemetry.Aggregator
}

func New(store *db.Store, cfg config.Config) http.Handler {
	s := &Server{store: store, cfg: cfg, auth: auth.New(store, time.Duration(cfg.SessionTTLSeconds)*time.Second), dispatch: dispatch.New(store), telemetry: telemetry.New(store)}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/api/login", s.login)
	mux.HandleFunc("/api/logout", s.logout)
	mux.HandleFunc("/api/plans", s.plans)
	mux.HandleFunc("/api/reservations", s.reservations)
	mux.HandleFunc("/api/incidents", s.incidents)
	return requestID(recoverer(mux))
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = strconv.FormatInt(time.Now().UnixNano(), 10)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				writeError(w, http.StatusInternalServerError, "internal_error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"code": code, "message": code})
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeError(w, 503, "database_unready")
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ready"})
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, "invalid_json")
		return
	}
	session, err := s.auth.Login(r.Context(), in.Username, in.Password)
	if err != nil {
		writeError(w, 401, "unauthorized")
		return
	}
	writeJSON(w, 200, session)
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := s.auth.Revoke(r.Context(), token); err != nil {
		writeError(w, 500, "logout_failed")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "revoked"})
}
func (s *Server) operator(r *http.Request) (model.Operator, error) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return s.auth.Authenticate(r.Context(), token)
}
func (s *Server) plans(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, "method_not_allowed")
		return
	}
	op, err := s.operator(r)
	if err != nil {
		writeError(w, 401, "unauthorized")
		return
	}
	if err := dispatch.RequireRole(op, model.RoleDispatcher, model.RoleSupervisor); err != nil {
		writeError(w, 403, "forbidden")
		return
	}
	var in struct {
		Name, Mode     string
		Capacity       int
		StartAt, EndAt string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, "invalid_json")
		return
	}
	start, _ := time.Parse(time.RFC3339, in.StartAt)
	end, _ := time.Parse(time.RFC3339, in.EndAt)
	p, err := s.dispatch.CreatePlan(r.Context(), op, in.Name, in.Mode, in.Capacity, start, end, r.Header.Get("X-Request-ID"))
	if err != nil {
		writeError(w, 400, "plan_rejected")
		return
	}
	writeJSON(w, 201, p)
}
func (s *Server) reservations(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, "method_not_allowed")
		return
	}
	op, err := s.operator(r)
	if err != nil {
		writeError(w, 401, "unauthorized")
		return
	}
	var in struct {
		PlanID  int64
		Vehicle string
		Weight  int
		Key     string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, 400, "invalid_json")
		return
	}
	res, err := s.dispatch.Reserve(r.Context(), op, in.PlanID, in.Vehicle, in.Weight, in.Key, r.Header.Get("X-Request-ID"))
	if err != nil {
		status := 409
		if errors.Is(err, dispatch.ErrCapacity) {
			status = 422
		}
		writeError(w, status, "reservation_rejected")
		return
	}
	writeJSON(w, 201, res)
}
func (s *Server) incidents(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, "method_not_allowed")
		return
	}
	if _, err := s.operator(r); err != nil {
		writeError(w, 401, "unauthorized")
		return
	}
	writeJSON(w, 201, map[string]string{"status": "accepted"})
}
func (s *Server) Context() context.Context { return context.Background() }
