package railguard

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}

func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS rail_detections(id TEXT PRIMARY KEY,section TEXT NOT NULL,object_class TEXT NOT NULL,status TEXT NOT NULL,risk INTEGER NOT NULL,version INTEGER NOT NULL,first_seen_at TEXT NOT NULL,last_seen_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS rail_observations(detection_id TEXT NOT NULL,sensor_id TEXT NOT NULL,kind TEXT NOT NULL,confidence REAL NOT NULL,observed_at TEXT NOT NULL,PRIMARY KEY(detection_id,sensor_id),FOREIGN KEY(detection_id) REFERENCES rail_detections(id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS rail_escalations(detection_id TEXT PRIMARY KEY,team TEXT NOT NULL,status TEXT NOT NULL,attempts INTEGER NOT NULL,lease_owner TEXT NOT NULL,claim_token TEXT NOT NULL DEFAULT '',lease_until TEXT NOT NULL,last_error TEXT NOT NULL,FOREIGN KEY(detection_id) REFERENCES rail_detections(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_rail_open ON rail_detections(section,status,risk DESC,last_seen_at)`,
		`CREATE INDEX IF NOT EXISTS idx_rail_escalation_due ON rail_escalations(status,lease_until)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate rail guard: %w", err)
		}
	}
	if err := ensureRailColumn(db, "claim_token", `ALTER TABLE rail_escalations ADD COLUMN claim_token TEXT NOT NULL DEFAULT ''`); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate rail claim token: %w", err)
	}
	return &Store{db: db, now: now}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) CreateDetection(ctx context.Context, input DetectionInput, team string) error {
	if err := input.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(team) == "" {
		return errors.New("response team is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	first, last := input.Signals[0].ObservedAt, input.Signals[0].ObservedAt
	for _, signal := range input.Signals[1:] {
		if signal.ObservedAt.Before(first) {
			first = signal.ObservedAt
		}
		if signal.ObservedAt.After(last) {
			last = signal.ObservedAt
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO rail_detections(id,section,object_class,status,risk,version,first_seen_at,last_seen_at) VALUES(?,?,?,'open',?,1,?,?)`, input.ID, input.Section, input.ObjectClass, input.Risk, railTime(first), railTime(last))
	if err != nil {
		return fmt.Errorf("insert rail detection: %w", err)
	}
	for _, signal := range input.Signals {
		_, err = tx.ExecContext(ctx, `INSERT INTO rail_observations(detection_id,sensor_id,kind,confidence,observed_at) VALUES(?,?,?,?,?)`, input.ID, signal.SensorID, signal.Kind, signal.Confidence, railTime(signal.ObservedAt))
		if err != nil {
			return fmt.Errorf("insert rail observation: %w", err)
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO rail_escalations(detection_id,team,status,attempts,lease_owner,claim_token,lease_until,last_error) VALUES(?,?,'pending',0,'','','','')`, input.ID, team)
	if err != nil {
		return fmt.Errorf("schedule rail escalation: %w", err)
	}
	return tx.Commit()
}

func (s *Store) ClaimEscalation(ctx context.Context, detectionID, owner string, leaseFor time.Duration) (Escalation, error) {
	if owner == "" || leaseFor <= 0 {
		return Escalation{}, errors.New("owner and lease duration are required")
	}
	now, until := s.now().UTC(), s.now().UTC().Add(leaseFor)
	token, err := newRailToken()
	if err != nil {
		return Escalation{}, err
	}
	result, err := s.db.ExecContext(ctx, `UPDATE rail_escalations SET status='sending',attempts=attempts+1,lease_owner=?,claim_token=?,lease_until=? WHERE detection_id=? AND (status='pending' OR (status='sending' AND lease_until<=?))`, owner, token, railTime(until), detectionID, railTime(now))
	if err != nil {
		return Escalation{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return Escalation{}, ErrEscalationClaimed
	}
	return s.Escalation(ctx, detectionID)
}

func (s *Store) FinishEscalation(ctx context.Context, detectionID, owner, token string, sendErr error) error {
	status, lastError := "sent", ""
	if sendErr != nil {
		status, lastError = "pending", sendErr.Error()
	}
	result, err := s.db.ExecContext(ctx, `UPDATE rail_escalations SET status=?,lease_owner='',claim_token='',lease_until='',last_error=? WHERE detection_id=? AND status='sending' AND lease_owner=? AND claim_token=?`, status, lastError, detectionID, owner, token)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrEscalationClaimed
	}
	return nil
}

func (s *Store) Resolve(ctx context.Context, detectionID string, expectedVersion int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE rail_detections SET status='resolved',version=version+1 WHERE id=? AND status='open' AND version=?`, detectionID, expectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrAlreadyResolved
	}
	if _, err := tx.ExecContext(ctx, `UPDATE rail_escalations SET status=CASE WHEN status='sent' THEN status ELSE 'cancelled' END,lease_owner='',claim_token='',lease_until='' WHERE detection_id=?`, detectionID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Detection(ctx context.Context, id string) (Detection, error) {
	var detection Detection
	var first, last string
	err := s.db.QueryRowContext(ctx, `SELECT id,section,object_class,status,risk,version,first_seen_at,last_seen_at FROM rail_detections WHERE id=?`, id).Scan(&detection.ID, &detection.Section, &detection.ObjectClass, &detection.Status, &detection.Risk, &detection.Version, &first, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return Detection{}, ErrDetectionNotFound
	}
	if err != nil {
		return Detection{}, err
	}
	detection.FirstSeenAt, _ = time.Parse(time.RFC3339Nano, first)
	detection.LastSeenAt, _ = time.Parse(time.RFC3339Nano, last)
	rows, err := s.db.QueryContext(ctx, `SELECT sensor_id,kind,confidence,observed_at FROM rail_observations WHERE detection_id=? ORDER BY observed_at,sensor_id`, id)
	if err != nil {
		return Detection{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var observation Observation
		var observed string
		if err := rows.Scan(&observation.SensorID, &observation.Kind, &observation.Confidence, &observed); err != nil {
			return Detection{}, err
		}
		observation.ObservedAt, _ = time.Parse(time.RFC3339Nano, observed)
		detection.Observations = append(detection.Observations, observation)
	}
	return detection, rows.Err()
}

func (s *Store) Escalation(ctx context.Context, id string) (Escalation, error) {
	var escalation Escalation
	var until string
	err := s.db.QueryRowContext(ctx, `SELECT detection_id,team,status,attempts,lease_owner,claim_token,lease_until,last_error FROM rail_escalations WHERE detection_id=?`, id).Scan(&escalation.DetectionID, &escalation.Team, &escalation.Status, &escalation.Attempts, &escalation.LeaseOwner, &escalation.ClaimToken, &until, &escalation.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		return Escalation{}, ErrDetectionNotFound
	}
	if err != nil {
		return Escalation{}, err
	}
	escalation.LeaseUntil, _ = time.Parse(time.RFC3339Nano, until)
	return escalation, nil
}

func (s *Store) OpenDetections(ctx context.Context, section string, minimumRisk, limit int) ([]Detection, error) {
	if section == "" || minimumRisk < 1 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid detection query")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,section,object_class,status,risk,version,first_seen_at,last_seen_at FROM rail_detections WHERE section=? AND status='open' AND risk>=? ORDER BY risk DESC,last_seen_at LIMIT ?`, section, minimumRisk, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	detections := make([]Detection, 0, limit)
	for rows.Next() {
		var d Detection
		var first, last string
		if err := rows.Scan(&d.ID, &d.Section, &d.ObjectClass, &d.Status, &d.Risk, &d.Version, &first, &last); err != nil {
			return nil, err
		}
		d.FirstSeenAt, _ = time.Parse(time.RFC3339Nano, first)
		d.LastSeenAt, _ = time.Parse(time.RFC3339Nano, last)
		detections = append(detections, d)
	}
	return detections, rows.Err()
}

func railTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func newRailToken() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create escalation claim token: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func ensureRailColumn(db *sql.DB, name, statement string) error {
	rows, err := db.Query(`PRAGMA table_info(rail_escalations)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var column, kind string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&cid, &column, &kind, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if column == name {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(statement)
	return err
}
