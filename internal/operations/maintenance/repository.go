package maintenance

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Repository struct{ DB *sql.DB }

func (r *Repository) Save(ctx context.Context, job Job) error {
	if r == nil || r.DB == nil {
		return fmt.Errorf("repository unavailable")
	}
	_, err := r.DB.ExecContext(ctx, `INSERT INTO operation_jobs(id,state,priority,due_at,owner,tags) VALUES(?,?,?,?,?,?)`, job.ID, job.State, job.Priority, job.DueAt.UTC().Format(time.RFC3339Nano), job.Owner, strings.Join(job.Tags, ","))
	return err
}
func (r *Repository) Load(ctx context.Context, id string) (Job, error) {
	var j Job
	var due, tags string
	err := r.DB.QueryRowContext(ctx, `SELECT id,state,priority,due_at,owner,tags FROM operation_jobs WHERE id=?`, id).Scan(&j.ID, &j.State, &j.Priority, &due, &j.Owner, &tags)
	if err != nil {
		return j, err
	}
	j.DueAt, _ = time.Parse(time.RFC3339Nano, due)
	if tags != "" {
		j.Tags = strings.Split(tags, ",")
	}
	return j, nil
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM operation_jobs WHERE id=?`, id)
	return err
}
func (r *Repository) Count(ctx context.Context, state string) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT count(*) FROM operation_jobs WHERE state=?`, state).Scan(&n)
	return n, err
}
func (r *Repository) Touch(ctx context.Context, id string, at time.Time) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE operation_jobs SET touched_at=? WHERE id=?`, at.UTC().Format(time.RFC3339Nano), id)
	return err
}
