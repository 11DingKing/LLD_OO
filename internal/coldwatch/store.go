package coldwatch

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
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS cold_shipments(id TEXT PRIMARY KEY,container_id TEXT NOT NULL UNIQUE,status TEXT NOT NULL,custodian TEXT NOT NULL,min_temperature REAL NOT NULL,max_temperature REAL NOT NULL,version INTEGER NOT NULL,last_reading_at TEXT NOT NULL,last_temperature REAL NOT NULL,consecutive_breaches INTEGER NOT NULL,created_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS cold_custody_events(id INTEGER PRIMARY KEY AUTOINCREMENT,shipment_id TEXT NOT NULL,from_custodian TEXT NOT NULL,to_custodian TEXT NOT NULL,actor TEXT NOT NULL,reason TEXT NOT NULL,transferred_at TEXT NOT NULL,shipment_version INTEGER NOT NULL,FOREIGN KEY(shipment_id) REFERENCES cold_shipments(id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS cold_readings(id TEXT PRIMARY KEY,shipment_id TEXT NOT NULL,sensor_id TEXT NOT NULL,temperature REAL NOT NULL,observed_at TEXT NOT NULL,received_at TEXT NOT NULL,signature TEXT NOT NULL,FOREIGN KEY(shipment_id) REFERENCES cold_shipments(id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS cold_excursions(id INTEGER PRIMARY KEY AUTOINCREMENT,shipment_id TEXT NOT NULL,status TEXT NOT NULL,opened_at TEXT NOT NULL,recovered_at TEXT NOT NULL,disposed_at TEXT NOT NULL,peak_temperature REAL NOT NULL,reading_count INTEGER NOT NULL,disposition TEXT NOT NULL,actor TEXT NOT NULL,FOREIGN KEY(shipment_id) REFERENCES cold_shipments(id) ON DELETE CASCADE)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_cold_open_excursion ON cold_excursions(shipment_id) WHERE status IN('open','recovered')`,
		`CREATE INDEX IF NOT EXISTS idx_cold_reading_timeline ON cold_readings(shipment_id,observed_at)`,
		`CREATE INDEX IF NOT EXISTS idx_cold_custodian ON cold_shipments(custodian,status,created_at)`,
	}
	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate cold watch: %w", err)
		}
	}
	return &Store{db: db, now: now}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Register(ctx context.Context, request RegisterRequest) error {
	if err := request.Validate(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := coldTime(s.now())
	shipment := request.Shipment
	_, err = tx.ExecContext(ctx, `INSERT INTO cold_shipments(id,container_id,status,custodian,min_temperature,max_temperature,version,last_reading_at,last_temperature,consecutive_breaches,created_at) VALUES(?,?, 'active',?,?,?,?, '',0,0,?)`, shipment.ID, shipment.ContainerID, shipment.Custodian, shipment.MinTemperature, shipment.MaxTemperature, 1, now)
	if err != nil {
		return fmt.Errorf("register cold shipment: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cold_custody_events(shipment_id,from_custodian,to_custodian,actor,reason,transferred_at,shipment_version) VALUES(?,'',?,?, 'registration',?,1)`, shipment.ID, shipment.Custodian, request.Actor, now)
	if err != nil {
		return fmt.Errorf("record initial custody: %w", err)
	}
	return tx.Commit()
}

func (s *Store) RecordReading(ctx context.Context, reading Reading) (Excursion, error) {
	now := s.now().UTC()
	if err := reading.Validate(now); err != nil {
		return Excursion{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Excursion{}, err
	}
	defer tx.Rollback()
	var shipment Shipment
	var lastAt string
	err = tx.QueryRowContext(ctx, `SELECT id,status,min_temperature,max_temperature,last_reading_at,last_temperature,consecutive_breaches FROM cold_shipments WHERE id=?`, reading.ShipmentID).Scan(&shipment.ID, &shipment.Status, &shipment.MinTemperature, &shipment.MaxTemperature, &lastAt, &shipment.LastTemperature, &shipment.ConsecutiveBreaches)
	if errors.Is(err, sql.ErrNoRows) {
		return Excursion{}, ErrShipmentMissing
	}
	if err != nil {
		return Excursion{}, err
	}
	if shipment.Status != "active" {
		return Excursion{}, ErrReadingRejected
	}
	shipment.LastReadingAt, _ = time.Parse(time.RFC3339Nano, lastAt)
	if !shipment.LastReadingAt.IsZero() && !reading.ObservedAt.After(shipment.LastReadingAt) {
		return Excursion{}, fmt.Errorf("%w: observation is not newer", ErrReadingRejected)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cold_readings(id,shipment_id,sensor_id,temperature,observed_at,received_at,signature) VALUES(?,?,?,?,?,?,?)`, reading.ID, reading.ShipmentID, reading.SensorID, reading.Temperature, coldTime(reading.ObservedAt), coldTime(now), reading.Signature)
	if err != nil {
		return Excursion{}, fmt.Errorf("store cold reading: %w", err)
	}
	outOfRange := reading.Temperature < shipment.MinTemperature || reading.Temperature > shipment.MaxTemperature
	breaches := 0
	if outOfRange {
		breaches = shipment.ConsecutiveBreaches + 1
	}
	_, err = tx.ExecContext(ctx, `UPDATE cold_shipments SET last_reading_at=?,last_temperature=?,consecutive_breaches=?,version=version+1 WHERE id=?`, coldTime(reading.ObservedAt), reading.Temperature, breaches, reading.ShipmentID)
	if err != nil {
		return Excursion{}, err
	}
	excursion, err := s.updateExcursion(ctx, tx, reading, outOfRange)
	if err != nil {
		return Excursion{}, err
	}
	if err := tx.Commit(); err != nil {
		return Excursion{}, err
	}
	return excursion, nil
}

func (s *Store) updateExcursion(ctx context.Context, tx *sql.Tx, reading Reading, outOfRange bool) (Excursion, error) {
	var excursion Excursion
	var opened, recovered string
	err := tx.QueryRowContext(ctx, `SELECT id,shipment_id,status,opened_at,recovered_at,peak_temperature,reading_count FROM cold_excursions WHERE shipment_id=? AND status IN('open','recovered')`, reading.ShipmentID).Scan(&excursion.ID, &excursion.ShipmentID, &excursion.Status, &opened, &recovered, &excursion.PeakTemperature, &excursion.ReadingCount)
	if errors.Is(err, sql.ErrNoRows) && !outOfRange {
		return Excursion{}, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		result, insertErr := tx.ExecContext(ctx, `INSERT INTO cold_excursions(shipment_id,status,opened_at,recovered_at,disposed_at,peak_temperature,reading_count,disposition,actor) VALUES(?,'open',?,'','',?,1,'','')`, reading.ShipmentID, coldTime(reading.ObservedAt), reading.Temperature)
		if insertErr != nil {
			return Excursion{}, insertErr
		}
		excursion.ID, _ = result.LastInsertId()
		excursion.ShipmentID = reading.ShipmentID
		excursion.Status = "open"
		excursion.OpenedAt = reading.ObservedAt
		excursion.PeakTemperature = reading.Temperature
		excursion.ReadingCount = 1
		return excursion, nil
	}
	if err != nil {
		return Excursion{}, err
	}
	excursion.OpenedAt, _ = time.Parse(time.RFC3339Nano, opened)
	excursion.RecoveredAt, _ = time.Parse(time.RFC3339Nano, recovered)
	if outOfRange {
		peak := excursion.PeakTemperature
		if reading.Temperature > peak {
			peak = reading.Temperature
		}
		_, err = tx.ExecContext(ctx, `UPDATE cold_excursions SET status='open',recovered_at='',peak_temperature=?,reading_count=reading_count+1 WHERE id=?`, peak, excursion.ID)
		excursion.Status = "open"
		excursion.PeakTemperature = peak
		excursion.ReadingCount++
		return excursion, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE cold_excursions SET status='recovered',recovered_at=?,reading_count=reading_count+1 WHERE id=? AND status='open'`, coldTime(reading.ObservedAt), excursion.ID)
	if err != nil {
		return Excursion{}, err
	}
	excursion.Status = "recovered"
	excursion.RecoveredAt = reading.ObservedAt
	excursion.ReadingCount++
	return excursion, nil
}

func (s *Store) Transfer(ctx context.Context, request TransferRequest) error {
	if request.ShipmentID == "" || request.FromCustodian == "" || request.ToCustodian == "" || request.Actor == "" || request.Reason == "" || request.FromCustodian == request.ToCustodian {
		return errors.New("valid custody transfer fields are required")
	}
	now := s.now().UTC()
	if request.EffectiveAt.Before(now.Add(-15*time.Minute)) || request.EffectiveAt.After(now.Add(15*time.Minute)) {
		return errors.New("custody transfer is outside the handoff window")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var open int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM cold_excursions WHERE shipment_id=? AND status IN('open','recovered')`, request.ShipmentID).Scan(&open); err != nil {
		return err
	}
	if open != 0 {
		return ErrExcursionOpen
	}
	result, err := tx.ExecContext(ctx, `UPDATE cold_shipments SET custodian=?,version=version+1 WHERE id=? AND status='active' AND custodian=? AND version=?`, request.ToCustodian, request.ShipmentID, request.FromCustodian, request.ExpectedVersion)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrCustodyConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cold_custody_events(shipment_id,from_custodian,to_custodian,actor,reason,transferred_at,shipment_version) VALUES(?,?,?,?,?,?,?)`, request.ShipmentID, request.FromCustodian, request.ToCustodian, request.Actor, request.Reason, coldTime(request.EffectiveAt), request.ExpectedVersion+1)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DisposeExcursion(ctx context.Context, shipmentID, disposition, actor string) error {
	if disposition == "" || actor == "" {
		return errors.New("disposition and actor are required")
	}
	result, err := s.db.ExecContext(ctx, `UPDATE cold_excursions SET status='disposed',disposed_at=?,disposition=?,actor=? WHERE shipment_id=? AND status='recovered'`, coldTime(s.now()), disposition, actor, shipmentID)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrExcursionOpen
	}
	return nil
}

func (s *Store) Shipment(ctx context.Context, id string) (Shipment, error) {
	var shipment Shipment
	var lastReading, created string
	err := s.db.QueryRowContext(ctx, `SELECT id,container_id,status,custodian,min_temperature,max_temperature,version,last_reading_at,last_temperature,consecutive_breaches,created_at FROM cold_shipments WHERE id=?`, id).Scan(&shipment.ID, &shipment.ContainerID, &shipment.Status, &shipment.Custodian, &shipment.MinTemperature, &shipment.MaxTemperature, &shipment.Version, &lastReading, &shipment.LastTemperature, &shipment.ConsecutiveBreaches, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Shipment{}, ErrShipmentMissing
	}
	if err != nil {
		return Shipment{}, err
	}
	shipment.LastReadingAt, _ = time.Parse(time.RFC3339Nano, lastReading)
	shipment.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return shipment, nil
}

func (s *Store) PendingExcursions(ctx context.Context, custodian string, limit int) ([]Excursion, error) {
	if custodian == "" || limit < 1 || limit > 100 {
		return nil, errors.New("custodian and valid limit are required")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT e.id,e.shipment_id,e.status,e.opened_at,e.recovered_at,e.disposed_at,e.peak_temperature,e.reading_count,e.disposition,e.actor FROM cold_excursions e JOIN cold_shipments s ON s.id=e.shipment_id WHERE s.custodian=? AND e.status IN('open','recovered') ORDER BY e.opened_at,e.id LIMIT ?`, custodian, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	excursions := make([]Excursion, 0, limit)
	for rows.Next() {
		var excursion Excursion
		var opened, recovered, disposed string
		if err := rows.Scan(&excursion.ID, &excursion.ShipmentID, &excursion.Status, &opened, &recovered, &disposed, &excursion.PeakTemperature, &excursion.ReadingCount, &excursion.Disposition, &excursion.Actor); err != nil {
			return nil, err
		}
		excursion.OpenedAt, _ = time.Parse(time.RFC3339Nano, opened)
		excursion.RecoveredAt, _ = time.Parse(time.RFC3339Nano, recovered)
		excursion.DisposedAt, _ = time.Parse(time.RFC3339Nano, disposed)
		excursions = append(excursions, excursion)
	}
	return excursions, rows.Err()
}

func coldTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}
