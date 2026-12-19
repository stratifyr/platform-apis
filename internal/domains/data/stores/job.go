package stores

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/datasource"
	"gofr.dev/pkg/gofr/http"
)

type JobStore interface {
	List(ctx *gofr.Context, filter *JobFilter, limit, offset int) ([]*Job, error)
	Count(ctx *gofr.Context, filter *JobFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*Job, error)
	Create(ctx *gofr.Context, marketHoliday *Job) (*Job, error)
	Update(ctx *gofr.Context, id int, marketHoliday *Job) (*Job, error)
	Delete(ctx *gofr.Context, id int) error
}

type JobFilter struct {
	Status string
}

type Job struct {
	ID        int
	Type      JobType
	Status    string
	Logs      *json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}

type jobStore struct{}

func NewJobStore() *jobStore {
	return &jobStore{}
}

func (*jobStore) List(ctx *gofr.Context, filter *JobFilter, limit, offset int) ([]*Job, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, type, status, logs, created_at, updated_at
              FROM jobs %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var jobs []*Job

	for rows.Next() {
		var job Job

		err = rows.Scan(&job.ID, &job.Type, &job.Status, &job.Logs, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		jobs = append(jobs, &job)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return jobs, nil
}

func (*jobStore) Count(ctx *gofr.Context, filter *JobFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM jobs %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (*jobStore) Retrieve(ctx *gofr.Context, id int) (*Job, error) {
	var job Job

	query := `SELECT id, type, status, logs, created_at, updated_at
              FROM jobs WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(&job.ID, &job.Type, &job.Status, &job.Logs, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "jobs", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	return &job, nil
}

func (s *jobStore) Create(ctx *gofr.Context, job *Job) (*Job, error) {
	query := "INSERT INTO jobs (type, status, logs, created_at, updated_at) VALUES (?, ?, ?, ?, ?)"

	result, err := ctx.SQL.ExecContext(ctx, query, job.Type, job.Status, job.Logs, job.CreatedAt, job.UpdatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *jobStore) Update(ctx *gofr.Context, id int, job *Job) (*Job, error) {
	query := `UPDATE jobs SET type = ?, status = ?, logs = ?, created_at = ?, updated_at = ?
              WHERE id = ?`

	_, err := ctx.SQL.ExecContext(ctx, query, job.Type, job.Status, job.Logs, job.CreatedAt, job.UpdatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, id)
}

func (*jobStore) Delete(ctx *gofr.Context, id int) error {
	_, err := ctx.SQL.ExecContext(ctx, `DELETE FROM jobs WHERE id = ?`, id)
	if err != nil {
		return datasource.ErrorDB{Err: err}
	}

	return nil
}

func (f *JobFilter) buildWhereClause() (clause string, values []any) {
	if f.Status != "" {
		clause += " AND status = ?"

		values = append(values, f.Status)
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
