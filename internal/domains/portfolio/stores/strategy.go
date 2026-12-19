package stores

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/datasource"
	"gofr.dev/pkg/gofr/http"
)

type StrategyStore interface {
	Index(ctx *gofr.Context, filter *StrategyFilter, limit, offset int) ([]*Strategy, error)
	Count(ctx *gofr.Context, filter *StrategyFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*Strategy, error)
	Create(ctx *gofr.Context, strategy *Strategy) (*Strategy, error)
	Update(ctx *gofr.Context, id int, strategy *Strategy) (*Strategy, error)
	Delete(ctx *gofr.Context, id int) error
}

type StrategyFilter struct {
	PortfolioIDs []int
}

type Strategy struct {
	ID                int
	PortfolioID       int
	Name              string
	RebalanceInterval int
	NoOfHoldings      int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	StrategyMetrics   []*StrategyMetric
}

type strategyStore struct {
	strategyMetricStore StrategyMetricStore
}

func NewStrategyStore(strategyMetricStore StrategyMetricStore) *strategyStore {
	return &strategyStore{strategyMetricStore: strategyMetricStore}
}

func (s *strategyStore) Index(ctx *gofr.Context, filter *StrategyFilter, limit, offset int) ([]*Strategy, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, portfolio_id, name, rebalance_interval, no_of_holdings, created_at, updated_at
              FROM strategies %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var strategies []*Strategy

	for rows.Next() {
		var st Strategy

		err = rows.Scan(&st.ID, &st.PortfolioID, &st.Name, &st.RebalanceInterval, &st.NoOfHoldings, &st.CreatedAt, &st.UpdatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		strategies = append(strategies, &st)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	for _, st := range strategies {
		st.StrategyMetrics, err = s.strategyMetricStore.Index(ctx, &StrategyMetricFilter{StrategyIDs: []int{st.ID}}, 0, 0)
		if err != nil {
			return nil, err
		}
	}

	return strategies, nil
}

func (*strategyStore) Count(ctx *gofr.Context, filter *StrategyFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM strategies %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (s *strategyStore) Retrieve(ctx *gofr.Context, id int) (*Strategy, error) {
	var st Strategy

	query := `SELECT id, portfolio_id, name, rebalance_interval, no_of_holdings, created_at, updated_at
              FROM strategies WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(&st.ID, &st.PortfolioID, &st.Name,
		&st.RebalanceInterval, &st.NoOfHoldings, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "strategies", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	st.StrategyMetrics, err = s.strategyMetricStore.Index(ctx, &StrategyMetricFilter{StrategyIDs: []int{id}}, 0, 0)
	if err != nil {
		return nil, err
	}

	return &st, nil
}

func (s *strategyStore) Create(ctx *gofr.Context, st *Strategy) (*Strategy, error) {
	query := `INSERT INTO strategies (portfolio_id, name, rebalance_interval, no_of_holdings, created_at, updated_at)
		      VALUES (?, ?, ?, ?, ?, ?)`

	result, err := ctx.SQL.ExecContext(ctx, query, st.PortfolioID, st.Name, st.RebalanceInterval, st.NoOfHoldings, st.CreatedAt, st.UpdatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	for i := range st.StrategyMetrics {
		st.StrategyMetrics[i].StrategyID = int(id)

		if _, err = s.strategyMetricStore.Create(ctx, st.StrategyMetrics[i]); err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *strategyStore) Update(ctx *gofr.Context, id int, st *Strategy) (*Strategy, error) {
	old, err := s.Retrieve(ctx, id)
	if err != nil {
		return nil, err
	}

	query := `UPDATE strategies SET portfolio_id = ?, name = ?, rebalance_interval = ?, no_of_holdings = ?, created_at = ?, updated_at = ?
              WHERE id = ?`

	_, err = ctx.SQL.ExecContext(ctx, query, st.PortfolioID, st.Name, st.RebalanceInterval, st.NoOfHoldings, st.CreatedAt, st.UpdatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	for i := range old.StrategyMetrics {
		isPresent := slices.ContainsFunc(st.StrategyMetrics, func(metric *StrategyMetric) bool {
			return metric.ID == old.StrategyMetrics[i].ID
		})

		if !isPresent {
			if err := s.strategyMetricStore.Delete(ctx, old.StrategyMetrics[i].ID); err != nil {
				return nil, err
			}
		}
	}

	for i := range st.StrategyMetrics {
		if st.StrategyMetrics[i].ID != 0 {
			if _, err = s.strategyMetricStore.Update(ctx, st.StrategyMetrics[i].ID, st.StrategyMetrics[i]); err != nil {
				return nil, datasource.ErrorDB{Err: err}
			}

			continue
		}

		if _, err = s.strategyMetricStore.Create(ctx, st.StrategyMetrics[i]); err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}
	}

	return s.Retrieve(ctx, id)
}

func (*strategyStore) Delete(ctx *gofr.Context, id int) error {
	_, err := ctx.SQL.ExecContext(ctx, `DELETE FROM strategies WHERE id = ?`, id)
	if err != nil {
		return datasource.ErrorDB{Err: err}
	}

	return nil
}

func (f *StrategyFilter) buildWhereClause() (clause string, values []any) {
	if len(f.PortfolioIDs) > 0 {
		var placeHolders = make([]string, 0, len(f.PortfolioIDs))

		for i := range f.PortfolioIDs {
			placeHolders = append(placeHolders, "?")
			values = append(values, f.PortfolioIDs[i])
		}

		clause += " AND portfolio_id IN (" + strings.Join(placeHolders, ", ") + ")"
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
