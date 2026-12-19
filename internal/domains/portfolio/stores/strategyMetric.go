package stores

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/datasource"
	"gofr.dev/pkg/gofr/http"
)

type StrategyMetricStore interface {
	Index(ctx *gofr.Context, filter *StrategyMetricFilter, limit, offset int) ([]*StrategyMetric, error)
	Count(ctx *gofr.Context, filter *StrategyMetricFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*StrategyMetric, error)
	Create(ctx *gofr.Context, strategyMetric *StrategyMetric) (*StrategyMetric, error)
	Update(ctx *gofr.Context, id int, strategyMetric *StrategyMetric) (*StrategyMetric, error)
	Delete(ctx *gofr.Context, id int) error
}

type StrategyMetricFilter struct {
	StrategyIDs []int
}

type StrategyMetric struct {
	ID         int
	StrategyID int
	MetricID   int
	Weight     float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type strategyMetricStore struct{}

func NewStrategyMetricStore() *strategyMetricStore {
	return &strategyMetricStore{}
}

func (*strategyMetricStore) Index(ctx *gofr.Context, filter *StrategyMetricFilter, limit, offset int) ([]*StrategyMetric, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, strategy_id, metric_id, weight, created_at, updated_at
              FROM strategy_metrics %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var strategyMetrics []*StrategyMetric

	for rows.Next() {
		var sm StrategyMetric

		err = rows.Scan(&sm.ID, &sm.StrategyID, &sm.MetricID, &sm.Weight, &sm.CreatedAt, &sm.UpdatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		strategyMetrics = append(strategyMetrics, &sm)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return strategyMetrics, nil
}

func (*strategyMetricStore) Count(ctx *gofr.Context, filter *StrategyMetricFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM strategy_metrics %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (*strategyMetricStore) Retrieve(ctx *gofr.Context, id int) (*StrategyMetric, error) {
	var sm StrategyMetric

	query := `SELECT id, strategy_id, metric_id, weight, created_at, updated_at
              FROM strategy_metrics WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(&sm.ID, &sm.StrategyID, &sm.MetricID, &sm.Weight, &sm.CreatedAt, &sm.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "strategy-metrics", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	return &sm, nil
}

func (s *strategyMetricStore) Create(ctx *gofr.Context, sm *StrategyMetric) (*StrategyMetric, error) {
	query := "INSERT INTO strategy_metrics (strategy_id, metric_id, weight, created_at, updated_at) VALUES (?, ?, ?, ?, ?)"

	result, err := ctx.SQL.ExecContext(ctx, query, sm.StrategyID, sm.MetricID, sm.Weight, sm.CreatedAt, sm.UpdatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *strategyMetricStore) Update(ctx *gofr.Context, id int, sm *StrategyMetric) (*StrategyMetric, error) {
	query := `UPDATE strategy_metrics SET strategy_id = ?, metric_id = ?, weight = ?, created_at = ?, updated_at = ?
              WHERE id = ?`

	_, err := ctx.SQL.ExecContext(ctx, query, sm.StrategyID, sm.MetricID, sm.Weight, sm.CreatedAt, sm.UpdatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, id)
}

func (*strategyMetricStore) Delete(ctx *gofr.Context, id int) error {
	_, err := ctx.SQL.ExecContext(ctx, `DELETE FROM strategy_metrics WHERE id = ?`, id)
	if err != nil {
		return datasource.ErrorDB{Err: err}
	}

	return nil
}

func (f *StrategyMetricFilter) buildWhereClause() (clause string, values []any) {
	if len(f.StrategyIDs) > 0 {
		var placeHolders = make([]string, 0, len(f.StrategyIDs))

		for i := range f.StrategyIDs {
			placeHolders = append(placeHolders, "?")
			values = append(values, f.StrategyIDs[i])
		}

		clause += " AND strategy_id IN (" + strings.Join(placeHolders, ", ") + ")"
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
