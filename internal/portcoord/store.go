package portcoord

import (
	"context"
	"database/sql"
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
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS port_berths(id TEXT PRIMARY KEY,terminal TEXT NOT NULL,max_draft REAL NOT NULL,available INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS port_calls(id TEXT PRIMARY KEY,vessel TEXT NOT NULL,terminal TEXT NOT NULL,status TEXT NOT NULL,berth_id TEXT NOT NULL,eta TEXT NOT NULL,etd TEXT NOT NULL,draft_meters REAL NOT NULL,version INTEGER NOT NULL,FOREIGN KEY(berth_id) REFERENCES port_berths(id))`,
		`CREATE TABLE IF NOT EXISTS port_crane_jobs(id TEXT PRIMARY KEY,call_id TEXT NOT NULL,crane TEXT NOT NULL,operation TEXT NOT NULL,status TEXT NOT NULL,sequence_no INTEGER NOT NULL,started_at TEXT NOT NULL,completed_at TEXT NOT NULL,UNIQUE(call_id,sequence_no),FOREIGN KEY(call_id) REFERENCES port_calls(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_port_window ON port_calls(berth_id,status,eta,etd)`,
		`CREATE INDEX IF NOT EXISTS idx_port_job_queue ON port_crane_jobs(crane,status,sequence_no)`,
	} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate port coordination: %w", err)
		}
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) RegisterBerth(ctx context.Context, berth Berth) error {
	if berth.ID == "" || berth.Terminal == "" || berth.MaxDraft <= 0 {
		return errors.New("invalid berth")
	}
	available := 0
	if berth.Available {
		available = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO port_berths(id,terminal,max_draft,available)VALUES(?,?,?,?) ON CONFLICT(id) DO UPDATE SET terminal=excluded.terminal,max_draft=excluded.max_draft,available=excluded.available`, berth.ID, berth.Terminal, berth.MaxDraft, available)
	return err
}

func (s *Store) PlanCall(ctx context.Context, request PlanRequest) (VesselCall, error) {
	if err := request.Validate(); err != nil {
		return VesselCall{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VesselCall{}, err
	}
	defer tx.Rollback()
	chosen := ""
	for _, id := range request.PreferredBerths {
		var terminal string
		var maxDraft float64
		var available int
		err := tx.QueryRowContext(ctx, `SELECT terminal,max_draft,available FROM port_berths WHERE id=?`, id).Scan(&terminal, &maxDraft, &available)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return VesselCall{}, err
		}
		if available == 0 || terminal != request.Call.Terminal || maxDraft < request.Call.DraftMeters {
			continue
		}
		var overlaps int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM port_calls WHERE berth_id=? AND status NOT IN('departed','cancelled') AND eta<? AND etd>?`, id, portTime(request.Call.ETD), portTime(request.Call.ETA)).Scan(&overlaps); err != nil {
			return VesselCall{}, err
		}
		if overlaps == 0 {
			chosen = id
			break
		}
	}
	if chosen == "" {
		return VesselCall{}, ErrBerthConflict
	}
	call := request.Call
	call.Status = "planned"
	call.Berth = chosen
	call.Version = 1
	_, err = tx.ExecContext(ctx, `INSERT INTO port_calls(id,vessel,terminal,status,berth_id,eta,etd,draft_meters,version)VALUES(?,?,?,?,?,?,?,?,?)`, call.ID, call.Vessel, call.Terminal, call.Status, call.Berth, portTime(call.ETA), portTime(call.ETD), call.DraftMeters, call.Version)
	if err != nil {
		return VesselCall{}, err
	}
	for _, job := range request.Jobs {
		_, err = tx.ExecContext(ctx, `INSERT INTO port_crane_jobs(id,call_id,crane,operation,status,sequence_no,started_at,completed_at)VALUES(?,?,?,?,'pending',?,'','')`, job.ID, call.ID, job.Crane, job.Operation, job.Sequence)
		if err != nil {
			return VesselCall{}, fmt.Errorf("insert crane job: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return VesselCall{}, err
	}
	return call, nil
}

func (s *Store) Arrive(ctx context.Context, id string, version int64) error {
	return s.transition(ctx, id, "planned", "arrived", version)
}
func (s *Store) Depart(ctx context.Context, id string, version int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var unfinished int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM port_crane_jobs WHERE call_id=? AND status!='complete'`, id).Scan(&unfinished); err != nil {
		return err
	}
	if unfinished != 0 {
		return ErrInvalidTransition
	}
	result, err := tx.ExecContext(ctx, `UPDATE port_calls SET status='departed',version=version+1 WHERE id=? AND status='arrived' AND version=?`, id, version)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrInvalidTransition
	}
	return tx.Commit()
}
func (s *Store) transition(ctx context.Context, id, from, to string, version int64) error {
	result, err := s.db.ExecContext(ctx, `UPDATE port_calls SET status=?,version=version+1 WHERE id=? AND status=? AND version=?`, to, id, from, version)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrInvalidTransition
	}
	return nil
}

func (s *Store) StartNextJob(ctx context.Context, callID, crane string) (CraneJob, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CraneJob{}, err
	}
	defer tx.Rollback()
	var job CraneJob
	err = tx.QueryRowContext(ctx, `SELECT id,call_id,crane,operation,status,sequence_no FROM port_crane_jobs WHERE call_id=? AND crane=? AND status='pending' AND NOT EXISTS(SELECT 1 FROM port_crane_jobs earlier WHERE earlier.call_id=port_crane_jobs.call_id AND earlier.sequence_no<port_crane_jobs.sequence_no AND earlier.status!='complete') ORDER BY sequence_no LIMIT 1`, callID, crane).Scan(&job.ID, &job.CallID, &job.Crane, &job.Operation, &job.Status, &job.Sequence)
	if errors.Is(err, sql.ErrNoRows) {
		return CraneJob{}, ErrInvalidTransition
	}
	if err != nil {
		return CraneJob{}, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE port_crane_jobs SET status='running',started_at=? WHERE id=? AND status='pending'`, portTime(s.now()), job.ID)
	if err != nil {
		return CraneJob{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return CraneJob{}, ErrInvalidTransition
	}
	if err := tx.Commit(); err != nil {
		return CraneJob{}, err
	}
	job.Status = "running"
	job.StartedAt = s.now().UTC()
	return job, nil
}
func (s *Store) CompleteJob(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE port_crane_jobs SET status='complete',completed_at=? WHERE id=? AND status='running'`, portTime(s.now()), id)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrInvalidTransition
	}
	return nil
}

func (s *Store) Call(ctx context.Context, id string) (VesselCall, error) {
	var call VesselCall
	var eta, etd string
	err := s.db.QueryRowContext(ctx, `SELECT id,vessel,terminal,status,berth_id,eta,etd,draft_meters,version FROM port_calls WHERE id=?`, id).Scan(&call.ID, &call.Vessel, &call.Terminal, &call.Status, &call.Berth, &eta, &etd, &call.DraftMeters, &call.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return VesselCall{}, ErrVesselNotFound
	}
	if err != nil {
		return VesselCall{}, err
	}
	call.ETA, _ = time.Parse(time.RFC3339Nano, eta)
	call.ETD, _ = time.Parse(time.RFC3339Nano, etd)
	return call, nil
}
func portTime(v time.Time) string {
	if v.IsZero() {
		return ""
	}
	return v.UTC().Format(time.RFC3339Nano)
}
