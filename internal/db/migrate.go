package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

func (s *Store) Migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS operators(id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, role TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE IF NOT EXISTS sessions(id TEXT PRIMARY KEY, operator_id INTEGER NOT NULL REFERENCES operators(id), expires_at TEXT NOT NULL, revoked INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE IF NOT EXISTS route_plans(id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, mode TEXT NOT NULL, status TEXT NOT NULL, capacity INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1, start_at TEXT NOT NULL, end_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS reservations(id INTEGER PRIMARY KEY AUTOINCREMENT, plan_id INTEGER NOT NULL REFERENCES route_plans(id), vehicle_id TEXT NOT NULL, weight INTEGER NOT NULL, status TEXT NOT NULL, idempotency_key TEXT NOT NULL, UNIQUE(plan_id,idempotency_key))`,
		`CREATE TABLE IF NOT EXISTS incidents(id INTEGER PRIMARY KEY AUTOINCREMENT, plan_id INTEGER NOT NULL REFERENCES route_plans(id), severity TEXT NOT NULL, state TEXT NOT NULL, description TEXT NOT NULL, created_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS telemetry(id INTEGER PRIMARY KEY AUTOINCREMENT, vehicle_id TEXT NOT NULL, plan_id INTEGER NOT NULL REFERENCES route_plans(id), speed REAL NOT NULL, temperature REAL NOT NULL, at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS audit_events(id INTEGER PRIMARY KEY AUTOINCREMENT, operator_id INTEGER NOT NULL REFERENCES operators(id), entity TEXT NOT NULL, entity_id INTEGER NOT NULL, action TEXT NOT NULL, outcome TEXT NOT NULL, request_id TEXT NOT NULL, at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS operation_jobs(id TEXT PRIMARY KEY,state TEXT NOT NULL,priority INTEGER NOT NULL,due_at TEXT NOT NULL,owner TEXT NOT NULL,tags TEXT NOT NULL,touched_at TEXT)`,
		`CREATE INDEX IF NOT EXISTS idx_reservations_plan ON reservations(plan_id,status)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_plan ON incidents(plan_id,state)`,
		`CREATE INDEX IF NOT EXISTS idx_telemetry_vehicle_at ON telemetry(vehicle_id,at)`,
	}
	for _, stmt := range stmts {
		if _, err := s.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migration: %w", err)
		}
	}
	if _, err := s.DB.ExecContext(ctx, `INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(1,datetime('now'))`); err != nil {
		return err
	}
	return seedOperators(ctx, s.DB)
}
func seedOperators(ctx context.Context, db *sql.DB) error {
	seeds := []struct {
		username string
		password string
		role     string
	}{
		{username: "dispatcher", password: "dispatcher", role: "dispatcher"},
		{username: "supervisor", password: "supervisor", role: "supervisor"},
		{username: "auditor", password: "auditor", role: "auditor"},
	}
	for _, seed := range seeds {
		var current string
		err := db.QueryRowContext(ctx, `SELECT password_hash FROM operators WHERE username=?`, seed.username).Scan(&current)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		exists := err == nil
		if err == nil && strings.HasPrefix(current, "$2") {
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(seed.password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash seed operator password: %w", err)
		}
		if !exists {
			_, err = db.ExecContext(ctx, `INSERT INTO operators(username,password_hash,role) VALUES(?,?,?)`, seed.username, string(hash), seed.role)
		} else {
			_, err = db.ExecContext(ctx, `UPDATE operators SET password_hash=?,role=? WHERE username=?`, string(hash), seed.role, seed.username)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
