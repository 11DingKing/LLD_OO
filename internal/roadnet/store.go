package roadnet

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
	statements := []string{
		`CREATE TABLE IF NOT EXISTS road_alerts(id TEXT PRIMARY KEY,corridor TEXT NOT NULL,kind TEXT NOT NULL,severity TEXT NOT NULL,status TEXT NOT NULL,message TEXT NOT NULL,version INTEGER NOT NULL,effective_at TEXT NOT NULL,expires_at TEXT NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS road_alert_deliveries(alert_id TEXT NOT NULL,channel TEXT NOT NULL,recipient TEXT NOT NULL,status TEXT NOT NULL,claim_token TEXT NOT NULL DEFAULT '',claimed_until TEXT NOT NULL DEFAULT '',attempts INTEGER NOT NULL,last_error TEXT NOT NULL,acknowledged_at TEXT NOT NULL,PRIMARY KEY(alert_id,channel,recipient),FOREIGN KEY(alert_id) REFERENCES road_alerts(id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS road_lamp_commands(alert_id TEXT NOT NULL,lamp_id TEXT NOT NULL,pattern TEXT NOT NULL,status TEXT NOT NULL,issued_at TEXT NOT NULL,applied_at TEXT NOT NULL,PRIMARY KEY(alert_id,lamp_id),FOREIGN KEY(alert_id) REFERENCES road_alerts(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_road_alert_active ON road_alerts(corridor,status,effective_at,expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_road_delivery_pending ON road_alert_deliveries(status,attempts)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate road network: %w", err)
		}
	}
	for _, migration := range []struct{ name, statement string }{
		{"claim_token", `ALTER TABLE road_alert_deliveries ADD COLUMN claim_token TEXT NOT NULL DEFAULT ''`},
		{"claimed_until", `ALTER TABLE road_alert_deliveries ADD COLUMN claimed_until TEXT NOT NULL DEFAULT ''`},
	} {
		if err := ensureRoadDeliveryColumn(db, migration.name, migration.statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate road delivery claim: %w", err)
		}
	}
	return &Store{db: db, now: now}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Publish(ctx context.Context, request PublishRequest) error {
	now := s.now().UTC()
	if err := request.Validate(now); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	alert := request.Alert
	_, err = tx.ExecContext(ctx, `INSERT INTO road_alerts(id,corridor,kind,severity,status,message,version,effective_at,expires_at,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, alert.ID, alert.Corridor, alert.Kind, alert.Severity, "active", alert.Message, 1, encodeTime(alert.EffectiveAt), encodeTime(alert.ExpiresAt), encodeTime(now))
	if err != nil {
		return fmt.Errorf("insert road alert: %w", err)
	}
	for _, delivery := range request.Deliveries {
		_, err = tx.ExecContext(ctx, `INSERT INTO road_alert_deliveries(alert_id,channel,recipient,status,claim_token,claimed_until,attempts,last_error,acknowledged_at) VALUES(?,?,?,'pending','','',0,'','')`, alert.ID, delivery.Channel, delivery.Recipient)
		if err != nil {
			return fmt.Errorf("insert road alert delivery: %w", err)
		}
	}
	for _, command := range request.Lamps {
		if command.LampID == "" || command.Pattern == "" {
			return errors.New("lamp id and pattern are required")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO road_lamp_commands(alert_id,lamp_id,pattern,status,issued_at,applied_at) VALUES(?,?,?,'pending',?,'')`, alert.ID, command.LampID, command.Pattern, encodeTime(now))
		if err != nil {
			return fmt.Errorf("insert lamp command: %w", err)
		}
	}
	return tx.Commit()
}

func (s *Store) ClaimDelivery(ctx context.Context, alertID, channel, recipient string, lease time.Duration) (Delivery, error) {
	if lease <= 0 {
		return Delivery{}, errors.New("delivery lease must be positive")
	}
	now := s.now().UTC()
	token, err := newRoadDeliveryToken()
	if err != nil {
		return Delivery{}, err
	}
	until := now.Add(lease)
	result, err := s.db.ExecContext(ctx, `UPDATE road_alert_deliveries SET status='sending',claim_token=?,claimed_until=? WHERE alert_id=? AND channel=? AND recipient=? AND (status IN('pending','retry') OR (status='sending' AND claimed_until<=?))`, token, encodeTime(until), alertID, channel, recipient, encodeTime(now))
	if err != nil {
		return Delivery{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return Delivery{}, ErrDeliveryMissing
	}
	return Delivery{AlertID: alertID, Channel: channel, Recipient: recipient, Status: "sending", ClaimToken: token, ClaimedUntil: until}, nil
}

func (s *Store) RecordDelivery(ctx context.Context, alertID, channel, recipient, token string, deliveryErr error) error {
	status := "delivered"
	lastError := ""
	acknowledged := encodeTime(s.now())
	if deliveryErr != nil {
		status = "retry"
		lastError = deliveryErr.Error()
		acknowledged = ""
	}
	result, err := s.db.ExecContext(ctx, `UPDATE road_alert_deliveries SET status=?,claim_token='',claimed_until='',attempts=attempts+1,last_error=?,acknowledged_at=? WHERE alert_id=? AND channel=? AND recipient=? AND status='sending' AND claim_token=?`, status, lastError, acknowledged, alertID, channel, recipient, token)
	if err != nil {
		return fmt.Errorf("record road alert delivery: %w", err)
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrDeliveryMissing
	}
	return nil
}

func (s *Store) ApplyLamp(ctx context.Context, alertID, lampID string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE road_lamp_commands SET status='applied',applied_at=? WHERE alert_id=? AND lamp_id=? AND status='pending'`, encodeTime(s.now()), alertID, lampID)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrAlertConflict
	}
	return nil
}

func (s *Store) Resolve(ctx context.Context, alertID string, expectedVersion int64) error {
	result, err := s.db.ExecContext(ctx, `UPDATE road_alerts SET status='resolved',version=version+1 WHERE id=? AND status='active' AND version=?`, alertID, expectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrAlertConflict
	}
	return nil
}

func (s *Store) Alert(ctx context.Context, id string) (Alert, error) {
	var alert Alert
	var effective, expires, created string
	err := s.db.QueryRowContext(ctx, `SELECT id,corridor,kind,severity,status,message,version,effective_at,expires_at,created_at FROM road_alerts WHERE id=?`, id).Scan(&alert.ID, &alert.Corridor, &alert.Kind, &alert.Severity, &alert.Status, &alert.Message, &alert.Version, &effective, &expires, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Alert{}, ErrAlertNotFound
	}
	if err != nil {
		return Alert{}, err
	}
	alert.EffectiveAt, _ = time.Parse(time.RFC3339Nano, effective)
	alert.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
	alert.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return alert, nil
}

func (s *Store) Active(ctx context.Context, corridor string, at time.Time, limit int) ([]Alert, error) {
	if strings.TrimSpace(corridor) == "" || limit < 1 || limit > 100 {
		return nil, errors.New("corridor and valid limit are required")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,corridor,kind,severity,status,message,version,effective_at,expires_at,created_at FROM road_alerts WHERE corridor=? AND status='active' AND effective_at<=? AND expires_at>? ORDER BY severity DESC,created_at LIMIT ?`, corridor, encodeTime(at), encodeTime(at), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	alerts := make([]Alert, 0, limit)
	for rows.Next() {
		var alert Alert
		var effective, expires, created string
		if err := rows.Scan(&alert.ID, &alert.Corridor, &alert.Kind, &alert.Severity, &alert.Status, &alert.Message, &alert.Version, &effective, &expires, &created); err != nil {
			return nil, err
		}
		alert.EffectiveAt, _ = time.Parse(time.RFC3339Nano, effective)
		alert.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
		alert.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		alerts = append(alerts, alert)
	}
	return alerts, rows.Err()
}

func encodeTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func newRoadDeliveryToken() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create road delivery token: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func ensureRoadDeliveryColumn(db *sql.DB, name, statement string) error {
	rows, err := db.Query(`PRAGMA table_info(road_alert_deliveries)`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid int
		var column, kind string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&cid, &column, &kind, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		if column == name {
			return rows.Close()
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	_, err = db.Exec(statement)
	return err
}
