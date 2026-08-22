package db

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/mattn/go-sqlite3"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationsCreateOperationalTables(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.DB.QueryRowContext(context.Background(), `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('operators','sessions','route_plans','reservations','incidents','telemetry','audit_events')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Fatalf("tables=%d", n)
	}
}
func TestTransactionRollback(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = s.WithTx(context.Background(), func(tx *sql.Tx) error { return errors.New("forced") })
	if err == nil {
		t.Fatal("expected rollback")
	}
}

func TestMigrationUpgradesLegacySeedPasswords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	raw, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = raw.Exec(`CREATE TABLE operators(id INTEGER PRIMARY KEY AUTOINCREMENT,username TEXT NOT NULL UNIQUE,password_hash TEXT NOT NULL,role TEXT NOT NULL,active INTEGER NOT NULL DEFAULT 1);INSERT INTO operators(username,password_hash,role) VALUES('dispatcher','dispatcher','dispatcher')`)
	if err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var passwordHash string
	if err := store.DB.QueryRow(`SELECT password_hash FROM operators WHERE username='dispatcher'`).Scan(&passwordHash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$2") || passwordHash == "dispatcher" {
		t.Fatalf("password was not upgraded: %q", passwordHash)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var reopenedHash string
	if err := reopened.DB.QueryRow(`SELECT password_hash FROM operators WHERE username='dispatcher'`).Scan(&reopenedHash); err != nil {
		t.Fatal(err)
	}
	if reopenedHash != passwordHash {
		t.Fatal("repeat migration replaced an already secure password hash")
	}
}
