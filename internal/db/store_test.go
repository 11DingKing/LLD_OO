package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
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
