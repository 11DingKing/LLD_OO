package checkpoints

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const maxHistoryPage = 200

type KeySummary struct {
	Namespace     string
	Key           string
	LatestVersion int64
	Versions      int
	UpdatedAt     time.Time
}

type rowScanner interface {
	Scan(...any) error
}

func (s *Store) AtVersion(ctx context.Context, namespace, key string, version int64) (Snapshot, error) {
	if err := validateLocator(namespace, key); err != nil {
		return Snapshot{}, err
	}
	if version < 1 {
		return Snapshot{}, fmt.Errorf("checkpoint version must be positive")
	}

	snapshot, err := scanSnapshot(s.db.QueryRowContext(ctx, `
		SELECT namespace, checkpoint_key, version, payload, checksum, created_at
		FROM state_checkpoints
		WHERE namespace = ? AND checkpoint_key = ? AND version = ?`, namespace, key, version))
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	return snapshot, err
}

func (s *Store) History(ctx context.Context, namespace, key string, beforeVersion int64, limit int) ([]Snapshot, error) {
	if err := validateLocator(namespace, key); err != nil {
		return nil, err
	}
	if limit < 1 || limit > maxHistoryPage {
		return nil, fmt.Errorf("history limit must be between 1 and %d", maxHistoryPage)
	}
	if beforeVersion < 0 {
		return nil, fmt.Errorf("before version cannot be negative")
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT namespace, checkpoint_key, version, payload, checksum, created_at
		FROM state_checkpoints
		WHERE namespace = ? AND checkpoint_key = ? AND (? = 0 OR version < ?)
		ORDER BY version DESC
		LIMIT ?`, namespace, key, beforeVersion, beforeVersion, limit)
	if err != nil {
		return nil, fmt.Errorf("query checkpoint history: %w", err)
	}
	defer rows.Close()

	history := make([]Snapshot, 0, limit)
	for rows.Next() {
		snapshot, err := scanSnapshot(rows)
		if err != nil {
			return nil, err
		}
		history = append(history, snapshot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate checkpoint history: %w", err)
	}
	return history, nil
}

func (s *Store) RestoreVersion(ctx context.Context, namespace, key string, sourceVersion, expectedLatest int64) (Snapshot, error) {
	if err := validateLocator(namespace, key); err != nil {
		return Snapshot{}, err
	}
	if sourceVersion < 1 || expectedLatest < 1 {
		return Snapshot{}, fmt.Errorf("source and expected versions must be positive")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Snapshot{}, fmt.Errorf("begin checkpoint restore: %w", err)
	}
	defer tx.Rollback()

	var latest int64
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(version), 0)
		FROM state_checkpoints
		WHERE namespace = ? AND checkpoint_key = ?`, namespace, key).Scan(&latest); err != nil {
		return Snapshot{}, fmt.Errorf("read latest checkpoint version: %w", err)
	}
	if latest != expectedLatest {
		return Snapshot{}, ErrVersionConflict
	}

	source, err := scanSnapshot(tx.QueryRowContext(ctx, `
		SELECT namespace, checkpoint_key, version, payload, checksum, created_at
		FROM state_checkpoints
		WHERE namespace = ? AND checkpoint_key = ? AND version = ?`, namespace, key, sourceVersion))
	if errors.Is(err, sql.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, err
	}

	restored := Snapshot{
		Namespace: namespace,
		Key:       key,
		Version:   latest + 1,
		Payload:   append([]byte(nil), source.Payload...),
		Checksum:  source.Checksum,
		CreatedAt: s.now().UTC(),
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO state_checkpoints(namespace, checkpoint_key, version, payload, checksum, created_at)
		VALUES(?, ?, ?, ?, ?, ?)`, restored.Namespace, restored.Key, restored.Version, restored.Payload, restored.Checksum, restored.CreatedAt.Format(time.RFC3339Nano))
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Snapshot{}, ErrVersionConflict
		}
		return Snapshot{}, fmt.Errorf("append restored checkpoint: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Snapshot{}, fmt.Errorf("commit checkpoint restore: %w", err)
	}
	return restored, nil
}

func (s *Store) ListKeys(ctx context.Context, namespace string, limit int) ([]KeySummary, error) {
	if strings.TrimSpace(namespace) == "" {
		return nil, fmt.Errorf("checkpoint namespace is required")
	}
	if limit < 1 || limit > maxHistoryPage {
		return nil, fmt.Errorf("key limit must be between 1 and %d", maxHistoryPage)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT namespace, checkpoint_key, MAX(version), COUNT(*), MAX(created_at)
		FROM state_checkpoints
		WHERE namespace = ?
		GROUP BY namespace, checkpoint_key
		ORDER BY MAX(created_at) DESC, checkpoint_key
		LIMIT ?`, namespace, limit)
	if err != nil {
		return nil, fmt.Errorf("list checkpoint keys: %w", err)
	}
	defer rows.Close()

	summaries := make([]KeySummary, 0, limit)
	for rows.Next() {
		var summary KeySummary
		var updated string
		if err := rows.Scan(&summary.Namespace, &summary.Key, &summary.LatestVersion, &summary.Versions, &updated); err != nil {
			return nil, fmt.Errorf("scan checkpoint key: %w", err)
		}
		summary.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
		if err != nil {
			return nil, fmt.Errorf("decode checkpoint key timestamp: %w", err)
		}
		summaries = append(summaries, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate checkpoint keys: %w", err)
	}
	return summaries, nil
}

func scanSnapshot(row rowScanner) (Snapshot, error) {
	var snapshot Snapshot
	var created string
	if err := row.Scan(&snapshot.Namespace, &snapshot.Key, &snapshot.Version, &snapshot.Payload, &snapshot.Checksum, &created); err != nil {
		return Snapshot{}, err
	}
	createdAt, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: invalid timestamp: %v", ErrCorrupt, err)
	}
	if checksum(snapshot.Payload) != snapshot.Checksum {
		return Snapshot{}, ErrCorrupt
	}
	snapshot.CreatedAt = createdAt
	snapshot.Payload = append([]byte(nil), snapshot.Payload...)
	return snapshot, nil
}

func validateLocator(namespace, key string) error {
	if strings.TrimSpace(namespace) == "" || strings.TrimSpace(key) == "" {
		return fmt.Errorf("checkpoint namespace and key are required")
	}
	return nil
}
