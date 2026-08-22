package checkpoints

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"time"
)

var (
	ErrNotFound        = errors.New("checkpoint not found")
	ErrCorrupt         = errors.New("checkpoint corrupt")
	ErrVersionConflict = errors.New("checkpoint version conflict")
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}
type Snapshot struct {
	Namespace, Key string
	Version        int64
	Payload        []byte
	Checksum       string
	CreatedAt      time.Time
}

func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS state_checkpoints(namespace TEXT NOT NULL,checkpoint_key TEXT NOT NULL,version INTEGER NOT NULL,payload BLOB NOT NULL,checksum TEXT NOT NULL,created_at TEXT NOT NULL,PRIMARY KEY(namespace,checkpoint_key,version));CREATE INDEX IF NOT EXISTS idx_checkpoint_latest ON state_checkpoints(namespace,checkpoint_key,version DESC)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Save(ctx context.Context, snapshot Snapshot, expectedPrevious int64) (Snapshot, error) {
	if snapshot.Namespace == "" || snapshot.Key == "" || len(snapshot.Payload) == 0 {
		return Snapshot{}, fmt.Errorf("invalid checkpoint")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback()
	var current sql.NullInt64
	if err = tx.QueryRowContext(ctx, `SELECT MAX(version) FROM state_checkpoints WHERE namespace=? AND checkpoint_key=?`, snapshot.Namespace, snapshot.Key).Scan(&current); err != nil {
		return Snapshot{}, err
	}
	actual := int64(0)
	if current.Valid {
		actual = current.Int64
	}
	if actual != expectedPrevious {
		return Snapshot{}, ErrVersionConflict
	}
	snapshot.Version = actual + 1
	snapshot.Checksum = checksum(snapshot.Payload)
	snapshot.CreatedAt = s.now().UTC()
	_, err = tx.ExecContext(ctx, `INSERT INTO state_checkpoints(namespace,checkpoint_key,version,payload,checksum,created_at)VALUES(?,?,?,?,?,?)`, snapshot.Namespace, snapshot.Key, snapshot.Version, snapshot.Payload, snapshot.Checksum, snapshot.CreatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return Snapshot{}, err
	}
	if err = tx.Commit(); err != nil {
		return Snapshot{}, err
	}
	snapshot.Payload = append([]byte(nil), snapshot.Payload...)
	return snapshot, nil
}
func (s *Store) Latest(ctx context.Context, namespace, key string) (Snapshot, error) {
	if err := validateLocator(namespace, key); err != nil {
		return Snapshot{}, err
	}
	snapshot, err := scanSnapshot(s.db.QueryRowContext(ctx, `SELECT namespace,checkpoint_key,version,payload,checksum,created_at FROM state_checkpoints WHERE namespace=? AND checkpoint_key=? ORDER BY version DESC LIMIT 1`, namespace, key))
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}
func (s *Store) RestoreJSON(ctx context.Context, namespace, key string, target any) (Snapshot, error) {
	if target == nil {
		return Snapshot{}, fmt.Errorf("restore target required")
	}
	snapshot, err := s.Latest(ctx, namespace, key)
	if err != nil {
		return Snapshot{}, err
	}
	if err = json.Unmarshal(snapshot.Payload, target); err != nil {
		return Snapshot{}, fmt.Errorf("%w: decode: %v", ErrCorrupt, err)
	}
	return snapshot, nil
}
func (s *Store) Prune(ctx context.Context, namespace, key string, keep int) (int64, error) {
	if keep < 1 {
		return 0, fmt.Errorf("keep must be positive")
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM state_checkpoints WHERE namespace=? AND checkpoint_key=? AND version NOT IN(SELECT version FROM state_checkpoints WHERE namespace=? AND checkpoint_key=? ORDER BY version DESC LIMIT ?)`, namespace, key, namespace, key, keep)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
func checksum(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}
