package parcelhub

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"time"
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
	for _, q := range []string{`CREATE TABLE IF NOT EXISTS parcel_batches(id TEXT PRIMARY KEY,hub TEXT NOT NULL,status TEXT NOT NULL,lane TEXT NOT NULL,owner TEXT NOT NULL,parcel_count INTEGER NOT NULL,routed_count INTEGER NOT NULL,failed_count INTEGER NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,completed_at TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS parcel_items(id TEXT PRIMARY KEY,batch_id TEXT NOT NULL,postal_code TEXT NOT NULL,service TEXT NOT NULL,status TEXT NOT NULL,route TEXT NOT NULL,claim_token TEXT NOT NULL DEFAULT '',claimed_until TEXT NOT NULL DEFAULT '',attempts INTEGER NOT NULL,last_error TEXT NOT NULL,FOREIGN KEY(batch_id) REFERENCES parcel_batches(id) ON DELETE CASCADE)`, `CREATE TABLE IF NOT EXISTS parcel_lane_leases(hub TEXT NOT NULL,lane TEXT NOT NULL,batch_id TEXT NOT NULL,owner TEXT NOT NULL,acquired_at TEXT NOT NULL,PRIMARY KEY(hub,lane),UNIQUE(batch_id),FOREIGN KEY(batch_id) REFERENCES parcel_batches(id) ON DELETE CASCADE)`, `CREATE INDEX IF NOT EXISTS idx_parcel_pending ON parcel_items(batch_id,status,attempts)`, `CREATE INDEX IF NOT EXISTS idx_parcel_batch_status ON parcel_batches(hub,status,created_at)`} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate parcel hub: %w", err)
		}
	}
	for _, migration := range []struct{ name, statement string }{
		{"claim_token", `ALTER TABLE parcel_items ADD COLUMN claim_token TEXT NOT NULL DEFAULT ''`},
		{"claimed_until", `ALTER TABLE parcel_items ADD COLUMN claimed_until TEXT NOT NULL DEFAULT ''`},
	} {
		if err := ensureParcelColumn(db, migration.name, migration.statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate parcel claim: %w", err)
		}
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Intake(ctx context.Context, intake Intake, owner string) error {
	if err := intake.Validate(); err != nil {
		return err
	}
	if owner == "" {
		return errors.New("lane owner required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := parcelTime(s.now())
	_, err = tx.ExecContext(ctx, `INSERT INTO parcel_batches(id,hub,status,lane,owner,parcel_count,routed_count,failed_count,version,created_at,completed_at)VALUES(?,?,? ,?,?,?,0,0,1,?,'')`, intake.Batch.ID, intake.Batch.Hub, "sorting", intake.Lane, owner, len(intake.Parcels), now)
	if err != nil {
		return fmt.Errorf("insert parcel batch: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO parcel_lane_leases(hub,lane,batch_id,owner,acquired_at)VALUES(?,?,?,?,?)`, intake.Batch.Hub, intake.Lane, intake.Batch.ID, owner, now)
	if err != nil {
		return errors.Join(ErrLaneBusy, err)
	}
	for _, parcel := range intake.Parcels {
		_, err = tx.ExecContext(ctx, `INSERT INTO parcel_items(id,batch_id,postal_code,service,status,route,claim_token,claimed_until,attempts,last_error)VALUES(?,?,?,?,?,'','','',0,'')`, parcel.ID, intake.Batch.ID, parcel.PostalCode, parcel.Service, "pending")
		if err != nil {
			return fmt.Errorf("insert parcel: %w", err)
		}
	}
	return tx.Commit()
}
func (s *Store) Next(ctx context.Context, batchID string) (Parcel, error) {
	now := s.now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Parcel{}, err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `SELECT id FROM parcel_items WHERE batch_id=? AND (status IN('pending','retry') OR (status='routing' AND claimed_until<=?)) ORDER BY attempts,id LIMIT 1`, batchID, parcelTime(now)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Parcel{}, ErrBatchMissing
	}
	if err != nil {
		return Parcel{}, err
	}
	token, err := newParcelToken()
	if err != nil {
		return Parcel{}, err
	}
	until := now.Add(5 * time.Minute)
	result, err := tx.ExecContext(ctx, `UPDATE parcel_items SET status='routing',claim_token=?,claimed_until=? WHERE id=? AND (status IN('pending','retry') OR (status='routing' AND claimed_until<=?))`, token, parcelTime(until), id, parcelTime(now))
	if err != nil {
		return Parcel{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return Parcel{}, ErrRouteConflict
	}
	var p Parcel
	var claimed string
	if err := tx.QueryRowContext(ctx, `SELECT id,batch_id,postal_code,service,status,route,claim_token,claimed_until,attempts,last_error FROM parcel_items WHERE id=?`, id).Scan(&p.ID, &p.BatchID, &p.PostalCode, &p.Service, &p.Status, &p.Route, &p.ClaimToken, &claimed, &p.Attempts, &p.LastError); err != nil {
		return Parcel{}, err
	}
	p.ClaimedUntil, _ = time.Parse(time.RFC3339Nano, claimed)
	if err := tx.Commit(); err != nil {
		return Parcel{}, err
	}
	return p, nil
}
func (s *Store) RecordDecision(ctx context.Context, parcelID, token string, decision RouteDecision, decisionErr error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var batchID, status, currentToken string
	if err := tx.QueryRowContext(ctx, `SELECT batch_id,status,claim_token FROM parcel_items WHERE id=?`, parcelID).Scan(&batchID, &status, &currentToken); err != nil {
		return err
	}
	if status != "routing" || currentToken != token || token == "" {
		return ErrRouteConflict
	}
	next := "routed"
	route := decision.Route
	lastError := ""
	if decisionErr != nil {
		lastError = decisionErr.Error()
		route = ""
		if decision.Retryable {
			next = "retry"
		} else {
			next = "failed"
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE parcel_items SET status=?,route=?,claim_token='',claimed_until='',attempts=attempts+1,last_error=? WHERE id=? AND status='routing' AND claim_token=?`, next, route, lastError, parcelID, token)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrRouteConflict
	}
	routedDelta, failedDelta := 0, 0
	if next == "routed" {
		routedDelta = 1
	}
	if next == "failed" {
		failedDelta = 1
	}
	_, err = tx.ExecContext(ctx, `UPDATE parcel_batches SET routed_count=routed_count+?,failed_count=failed_count+?,version=version+1 WHERE id=?`, routedDelta, failedDelta, batchID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) Complete(ctx context.Context, batchID, owner string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var remaining int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM parcel_items WHERE batch_id=? AND status IN('pending','retry','routing')`, batchID).Scan(&remaining); err != nil {
		return err
	}
	if remaining != 0 {
		return ErrRouteConflict
	}
	result, err := tx.ExecContext(ctx, `UPDATE parcel_batches SET status='complete',completed_at=?,version=version+1 WHERE id=? AND status='sorting' AND owner=?`, parcelTime(s.now()), batchID, owner)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrRouteConflict
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM parcel_lane_leases WHERE batch_id=? AND owner=?`, batchID, owner); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) Batch(ctx context.Context, id string) (Batch, error) {
	var b Batch
	var created, completed string
	err := s.db.QueryRowContext(ctx, `SELECT id,hub,status,lane,owner,parcel_count,routed_count,failed_count,version,created_at,completed_at FROM parcel_batches WHERE id=?`, id).Scan(&b.ID, &b.Hub, &b.Status, &b.Lane, &b.Owner, &b.ParcelCount, &b.RoutedCount, &b.FailedCount, &b.Version, &created, &completed)
	if errors.Is(err, sql.ErrNoRows) {
		return Batch{}, ErrBatchMissing
	}
	if err != nil {
		return Batch{}, err
	}
	b.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	b.CompletedAt, _ = time.Parse(time.RFC3339Nano, completed)
	return b, nil
}
func (s *Store) LaneOwner(ctx context.Context, hub, lane string) (string, error) {
	var owner string
	err := s.db.QueryRowContext(ctx, `SELECT owner FROM parcel_lane_leases WHERE hub=? AND lane=?`, hub, lane).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return owner, err
}
func parcelTime(v time.Time) string {
	if v.IsZero() {
		return ""
	}
	return v.UTC().Format(time.RFC3339Nano)
}

func newParcelToken() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create parcel claim token: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func ensureParcelColumn(db *sql.DB, name, statement string) error {
	rows, err := db.Query(`PRAGMA table_info(parcel_items)`)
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
