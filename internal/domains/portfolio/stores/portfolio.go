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

type PortfolioStore interface {
	Index(ctx *gofr.Context, filter *PortfolioFilter, limit, offset int) ([]*Portfolio, error)
	Count(ctx *gofr.Context, filter *PortfolioFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*Portfolio, error)
	Create(ctx *gofr.Context, universe *Portfolio) (*Portfolio, error)
	Update(ctx *gofr.Context, id int, universe *Portfolio) (*Portfolio, error)
	Delete(ctx *gofr.Context, id int) error
}

type PortfolioFilter struct {
	UserID int
}

type Portfolio struct {
	ID          int
	UserID      int
	Name        string
	CashBalance float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type portfolioStore struct{}

func NewPortfolioStore() *portfolioStore {
	return &portfolioStore{}
}

func (*portfolioStore) Index(ctx *gofr.Context, filter *PortfolioFilter, limit, offset int) ([]*Portfolio, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, user_id, name, cash_balance, created_at, updated_at
              FROM portfolios %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var portfolios []*Portfolio

	for rows.Next() {
		var p Portfolio

		err = rows.Scan(&p.ID, &p.UserID, &p.Name, &p.CashBalance, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		portfolios = append(portfolios, &p)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return portfolios, nil
}

func (*portfolioStore) Count(ctx *gofr.Context, filter *PortfolioFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM portfolios %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (*portfolioStore) Retrieve(ctx *gofr.Context, id int) (*Portfolio, error) {
	var p Portfolio

	query := `SELECT id, user_id, name, cash_balance, created_at, updated_at
              FROM portfolios WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.UserID, &p.Name, &p.CashBalance, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "portfolios", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	return &p, nil
}

func (s *portfolioStore) Create(ctx *gofr.Context, p *Portfolio) (*Portfolio, error) {
	query := `INSERT INTO portfolios (user_id, name, cash_balance, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`

	result, err := ctx.SQL.ExecContext(ctx, query, p.UserID, p.Name, p.CashBalance, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *portfolioStore) Update(ctx *gofr.Context, id int, p *Portfolio) (*Portfolio, error) {
	query := `UPDATE portfolios SET user_id = ?, name = ?, cash_balance = ?, created_at = ?, updated_at = ?
              WHERE id = ?`

	_, err := ctx.SQL.ExecContext(ctx, query, p.UserID, p.Name, p.CashBalance, p.CreatedAt, p.UpdatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, id)
}

func (*portfolioStore) Delete(ctx *gofr.Context, id int) error {
	_, err := ctx.SQL.ExecContext(ctx, `DELETE FROM portfolios WHERE id = ?`, id)
	if err != nil {
		return datasource.ErrorDB{Err: err}
	}

	return nil
}

func (f *PortfolioFilter) buildWhereClause() (clause string, values []any) {
	if f.UserID != 0 {
		clause += " AND user_id = ?"

		values = append(values, f.UserID)
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
