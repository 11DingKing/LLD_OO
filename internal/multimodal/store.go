package multimodal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
		`CREATE TABLE IF NOT EXISTS transport_legs(id TEXT PRIMARY KEY,mode TEXT NOT NULL,operator TEXT NOT NULL,origin TEXT NOT NULL,destination TEXT NOT NULL,departure_at TEXT NOT NULL,arrival_at TEXT NOT NULL,capacity INTEGER NOT NULL,reserved INTEGER NOT NULL,version INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS multimodal_journeys(id TEXT PRIMARY KEY,passenger_id TEXT NOT NULL,status TEXT NOT NULL,party_size INTEGER NOT NULL,current_leg INTEGER NOT NULL,version INTEGER NOT NULL,request_id TEXT NOT NULL UNIQUE,created_at TEXT NOT NULL,cancelled_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS multimodal_journey_legs(journey_id TEXT NOT NULL,leg_id TEXT NOT NULL,sequence INTEGER NOT NULL,status TEXT NOT NULL,hold_status TEXT NOT NULL,boarded_at TEXT NOT NULL,arrived_at TEXT NOT NULL,connection_by TEXT NOT NULL,PRIMARY KEY(journey_id,sequence),UNIQUE(journey_id,leg_id),FOREIGN KEY(journey_id) REFERENCES multimodal_journeys(id) ON DELETE CASCADE,FOREIGN KEY(leg_id) REFERENCES transport_legs(id))`,
		`CREATE TABLE IF NOT EXISTS multimodal_compensations(id INTEGER PRIMARY KEY AUTOINCREMENT,journey_id TEXT NOT NULL,leg_id TEXT NOT NULL,kind TEXT NOT NULL,status TEXT NOT NULL,attempts INTEGER NOT NULL,last_error TEXT NOT NULL,created_at TEXT NOT NULL,completed_at TEXT NOT NULL,UNIQUE(journey_id,leg_id,kind),FOREIGN KEY(journey_id) REFERENCES multimodal_journeys(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_transport_departure ON transport_legs(origin,destination,departure_at)`,
		`CREATE INDEX IF NOT EXISTS idx_multimodal_active ON multimodal_journeys(passenger_id,status,created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_multimodal_compensation ON multimodal_compensations(status,attempts,created_at)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate multimodal store: %w", err)
		}
	}
	return &Store{db: db, now: now}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) AddLeg(ctx context.Context, leg Leg) error {
	if err := leg.Validate(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO transport_legs(id,mode,operator,origin,destination,departure_at,arrival_at,capacity,reserved,version) VALUES(?,?,?,?,?,?,?,?,0,1)`, leg.ID, leg.Mode, leg.Operator, leg.Origin, leg.Destination, journeyTime(leg.DepartureAt), journeyTime(leg.ArrivalAt), leg.Capacity)
	if err != nil {
		return fmt.Errorf("add transport leg: %w", err)
	}
	return nil
}

func (s *Store) Plan(ctx context.Context, request PlanRequest) (Journey, error) {
	if err := request.Validate(); err != nil {
		return Journey{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Journey{}, err
	}
	defer tx.Rollback()
	if existing, found, err := findJourneyByRequest(ctx, tx, request.RequestID); err != nil {
		return Journey{}, err
	} else if found {
		return existing, nil
	}
	legs := make([]Leg, 0, len(request.LegIDs))
	for _, legID := range request.LegIDs {
		leg, err := loadLeg(ctx, tx, legID)
		if err != nil {
			return Journey{}, err
		}
		legs = append(legs, leg)
	}
	if err := validateItinerary(legs, request.RequestedAt); err != nil {
		return Journey{}, err
	}
	for _, leg := range legs {
		result, err := tx.ExecContext(ctx, `UPDATE transport_legs SET reserved=reserved+?,version=version+1 WHERE id=? AND reserved+?<=capacity AND version=?`, request.Journey.PartySize, leg.ID, request.Journey.PartySize, leg.Version)
		if err != nil {
			return Journey{}, err
		}
		changed, _ := result.RowsAffected()
		if changed != 1 {
			return Journey{}, fmt.Errorf("%w: leg %s", ErrCapacityUnavailable, leg.ID)
		}
	}
	now := s.now().UTC()
	journey := request.Journey
	journey.Status = "reserved"
	journey.CurrentLeg = 0
	journey.Version = 1
	journey.CreatedAt = now
	_, err = tx.ExecContext(ctx, `INSERT INTO multimodal_journeys(id,passenger_id,status,party_size,current_leg,version,request_id,created_at,cancelled_at) VALUES(?,?, 'reserved',?,0,1,?,?,'')`, journey.ID, journey.PassengerID, journey.PartySize, request.RequestID, journeyTime(now))
	if err != nil {
		return Journey{}, fmt.Errorf("create multimodal journey: %w", err)
	}
	for sequence, leg := range legs {
		connectionBy := leg.DepartureAt.Add(-10 * time.Minute)
		_, err := tx.ExecContext(ctx, `INSERT INTO multimodal_journey_legs(journey_id,leg_id,sequence,status,hold_status,boarded_at,arrived_at,connection_by) VALUES(?,?,?,'reserved','held','','',?)`, journey.ID, leg.ID, sequence, journeyTime(connectionBy))
		if err != nil {
			return Journey{}, fmt.Errorf("attach journey leg: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Journey{}, err
	}
	return journey, nil
}

func validateItinerary(legs []Leg, requestedAt time.Time) error {
	for index, leg := range legs {
		if !leg.DepartureAt.After(requestedAt) {
			return errors.New("journey contains an already departed leg")
		}
		if index == 0 {
			continue
		}
		previous := legs[index-1]
		if previous.Destination != leg.Origin {
			return errors.New("journey legs do not connect")
		}
		connection := leg.DepartureAt.Sub(previous.ArrivalAt)
		if connection < 20*time.Minute || connection > 12*time.Hour {
			return errors.New("journey connection time is invalid")
		}
	}
	return nil
}

func (s *Store) Board(ctx context.Context, journeyID, legID string, expectedVersion int64, boardedAt time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var sequence int
	var legStatus, journeyStatus string
	var current int
	err = tx.QueryRowContext(ctx, `SELECT jl.sequence,jl.status,j.status,j.current_leg FROM multimodal_journey_legs jl JOIN multimodal_journeys j ON j.id=jl.journey_id WHERE jl.journey_id=? AND jl.leg_id=?`, journeyID, legID).Scan(&sequence, &legStatus, &journeyStatus, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrJourneyMissing
	}
	if err != nil {
		return err
	}
	if sequence != current || legStatus != "reserved" || (journeyStatus != "reserved" && journeyStatus != "in_transit") {
		return ErrJourneyConflict
	}
	result, err := tx.ExecContext(ctx, `UPDATE multimodal_journeys SET status='in_transit',version=version+1 WHERE id=? AND version=?`, journeyID, expectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrJourneyConflict
	}
	if _, err := tx.ExecContext(ctx, `UPDATE multimodal_journey_legs SET status='boarded',boarded_at=? WHERE journey_id=? AND sequence=? AND status='reserved'`, journeyTime(boardedAt), journeyID, sequence); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ConfirmConnection(ctx context.Context, request ConnectionRequest) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var arrivedSequence, nextSequence int
	var arrivedStatus, nextStatus, connectionBy string
	err = tx.QueryRowContext(ctx, `SELECT sequence,status FROM multimodal_journey_legs WHERE journey_id=? AND leg_id=?`, request.JourneyID, request.ArrivedLegID).Scan(&arrivedSequence, &arrivedStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrJourneyMissing
	}
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT sequence,status,connection_by FROM multimodal_journey_legs WHERE journey_id=? AND leg_id=?`, request.JourneyID, request.NextLegID).Scan(&nextSequence, &nextStatus, &connectionBy)
	if err != nil {
		return err
	}
	deadline, _ := time.Parse(time.RFC3339Nano, connectionBy)
	if arrivedStatus != "boarded" || nextStatus != "reserved" || nextSequence != arrivedSequence+1 {
		return ErrJourneyConflict
	}
	if request.ArrivalTime.After(deadline) {
		return ErrConnectionWindow
	}
	result, err := tx.ExecContext(ctx, `UPDATE multimodal_journeys SET current_leg=?,version=version+1 WHERE id=? AND current_leg=? AND version=?`, nextSequence, request.JourneyID, arrivedSequence, request.ExpectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrJourneyConflict
	}
	if _, err := tx.ExecContext(ctx, `UPDATE multimodal_journey_legs SET status='arrived',arrived_at=? WHERE journey_id=? AND sequence=?`, journeyTime(request.ArrivalTime), request.JourneyID, arrivedSequence); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Cancel(ctx context.Context, journeyID string, expectedVersion int64, reason string) error {
	if reason == "" {
		return errors.New("cancellation reason is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var partySize int
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status,party_size FROM multimodal_journeys WHERE id=?`, journeyID).Scan(&status, &partySize); errors.Is(err, sql.ErrNoRows) {
		return ErrJourneyMissing
	} else if err != nil {
		return err
	}
	if status == "completed" || status == "cancelled" {
		return ErrJourneyConflict
	}
	rows, err := tx.QueryContext(ctx, `SELECT leg_id,status,hold_status FROM multimodal_journey_legs WHERE journey_id=? ORDER BY sequence`, journeyID)
	if err != nil {
		return err
	}
	type heldLeg struct{ id, status, hold string }
	legs := make([]heldLeg, 0, 4)
	for rows.Next() {
		var leg heldLeg
		if err := rows.Scan(&leg.id, &leg.status, &leg.hold); err != nil {
			rows.Close()
			return err
		}
		legs = append(legs, leg)
	}
	rows.Close()
	for _, leg := range legs {
		if leg.hold != "held" || leg.status == "arrived" {
			continue
		}
		kind := "release_capacity"
		if leg.status == "boarded" {
			kind = "operator_reconciliation"
		} else {
			result, err := tx.ExecContext(ctx, `UPDATE transport_legs SET reserved=reserved-?,version=version+1 WHERE id=? AND reserved>=?`, partySize, leg.id, partySize)
			if err != nil {
				return err
			}
			changed, _ := result.RowsAffected()
			if changed != 1 {
				return ErrJourneyConflict
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO multimodal_compensations(journey_id,leg_id,kind,status,attempts,last_error,created_at,completed_at) VALUES(?,?,?,'pending',0,'',?,'')`, journeyID, leg.id, kind, journeyTime(s.now()))
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE multimodal_journey_legs SET status='cancelled',hold_status='released' WHERE journey_id=? AND leg_id=?`, journeyID, leg.id); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE multimodal_journeys SET status='cancelled',cancelled_at=?,version=version+1 WHERE id=? AND version=?`, journeyTime(s.now()), journeyID, expectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrJourneyConflict
	}
	return tx.Commit()
}

func (s *Store) Journey(ctx context.Context, id string) (Journey, []JourneyLeg, error) {
	var journey Journey
	var created, cancelled string
	err := s.db.QueryRowContext(ctx, `SELECT id,passenger_id,status,party_size,current_leg,version,created_at,cancelled_at FROM multimodal_journeys WHERE id=?`, id).Scan(&journey.ID, &journey.PassengerID, &journey.Status, &journey.PartySize, &journey.CurrentLeg, &journey.Version, &created, &cancelled)
	if errors.Is(err, sql.ErrNoRows) {
		return Journey{}, nil, ErrJourneyMissing
	}
	if err != nil {
		return Journey{}, nil, err
	}
	journey.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	journey.CancelledAt, _ = time.Parse(time.RFC3339Nano, cancelled)
	rows, err := s.db.QueryContext(ctx, `SELECT journey_id,leg_id,sequence,status,hold_status,boarded_at,arrived_at,connection_by FROM multimodal_journey_legs WHERE journey_id=? ORDER BY sequence`, id)
	if err != nil {
		return Journey{}, nil, err
	}
	defer rows.Close()
	legs := make([]JourneyLeg, 0, 4)
	for rows.Next() {
		var leg JourneyLeg
		var boarded, arrived, connection string
		if err := rows.Scan(&leg.JourneyID, &leg.LegID, &leg.Sequence, &leg.Status, &leg.HoldStatus, &boarded, &arrived, &connection); err != nil {
			return Journey{}, nil, err
		}
		leg.BoardedAt, _ = time.Parse(time.RFC3339Nano, boarded)
		leg.ArrivedAt, _ = time.Parse(time.RFC3339Nano, arrived)
		leg.ConnectionBy, _ = time.Parse(time.RFC3339Nano, connection)
		legs = append(legs, leg)
	}
	return journey, legs, rows.Err()
}

func (s *Store) Reserved(ctx context.Context, legID string) (int, error) {
	var reserved int
	err := s.db.QueryRowContext(ctx, `SELECT reserved FROM transport_legs WHERE id=?`, legID).Scan(&reserved)
	return reserved, err
}

func loadLeg(ctx context.Context, tx *sql.Tx, id string) (Leg, error) {
	var leg Leg
	var departure, arrival string
	err := tx.QueryRowContext(ctx, `SELECT id,mode,operator,origin,destination,departure_at,arrival_at,capacity,reserved,version FROM transport_legs WHERE id=?`, id).Scan(&leg.ID, &leg.Mode, &leg.Operator, &leg.Origin, &leg.Destination, &departure, &arrival, &leg.Capacity, &leg.Reserved, &leg.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return Leg{}, ErrJourneyMissing
	}
	leg.DepartureAt, _ = time.Parse(time.RFC3339Nano, departure)
	leg.ArrivalAt, _ = time.Parse(time.RFC3339Nano, arrival)
	return leg, err
}

func findJourneyByRequest(ctx context.Context, tx *sql.Tx, requestID string) (Journey, bool, error) {
	var journey Journey
	err := tx.QueryRowContext(ctx, `SELECT id,passenger_id,status,party_size,current_leg,version FROM multimodal_journeys WHERE request_id=?`, requestID).Scan(&journey.ID, &journey.PassengerID, &journey.Status, &journey.PartySize, &journey.CurrentLeg, &journey.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return Journey{}, false, nil
	}
	return journey, err == nil, err
}

func journeyTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}
