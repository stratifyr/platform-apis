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

type UserIdentityStore interface {
	Index(ctx *gofr.Context, filter *UserIdentityFilter, limit, offset int) ([]*UserIdentity, error)
	Count(ctx *gofr.Context, filter *UserIdentityFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*UserIdentity, error)
	Create(ctx *gofr.Context, ub *UserIdentity) (*UserIdentity, error)
	Update(ctx *gofr.Context, id int, ub *UserIdentity) (*UserIdentity, error)
}

type UserIdentityFilter struct {
	UserID             int
	AuthProvider       AuthProvider
	AuthProviderUserID string
}

type UserIdentity struct {
	ID                 int
	UserID             int
	AuthProvider       AuthProvider
	AuthProviderUserID string
	CreatedAt          time.Time
}

type userIdentityStore struct{}

func NewUserIdentityStore() *userIdentityStore {
	return &userIdentityStore{}
}

func (*userIdentityStore) Index(ctx *gofr.Context, filter *UserIdentityFilter, limit, offset int) ([]*UserIdentity, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, user_id, auth_provider, auth_provider_user_id, created_at
              FROM user_identities %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var userIdentities []*UserIdentity

	for rows.Next() {
		var ui UserIdentity

		err = rows.Scan(&ui.ID, &ui.UserID, &ui.AuthProvider, &ui.AuthProviderUserID, &ui.CreatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		userIdentities = append(userIdentities, &ui)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return userIdentities, nil
}

func (*userIdentityStore) Count(ctx *gofr.Context, filter *UserIdentityFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM user_identities %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (*userIdentityStore) Retrieve(ctx *gofr.Context, id int) (*UserIdentity, error) {
	var ui UserIdentity

	query := `SELECT id, user_id, auth_provider, auth_provider_user_id, created_at
              FROM user_identities WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(&ui.ID, &ui.UserID, &ui.AuthProvider, &ui.AuthProviderUserID, &ui.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "user_identities", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	return &ui, nil
}

func (s *userIdentityStore) Create(ctx *gofr.Context, ui *UserIdentity) (*UserIdentity, error) {
	query := `INSERT INTO user_identities (user_id, auth_provider, auth_provider_user_id, created_at) 
              VALUES (?, ?, ?, ?)`

	result, err := ctx.SQL.ExecContext(ctx, query, ui.UserID, ui.AuthProvider, ui.AuthProviderUserID, ui.CreatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *userIdentityStore) Update(ctx *gofr.Context, id int, ui *UserIdentity) (*UserIdentity, error) {
	query := `UPDATE user_identities SET user_id = ?, auth_provider = ?, auth_provider_user_id = ?, created_at = ?
              WHERE id = ?`

	_, err := ctx.SQL.ExecContext(ctx, query, ui.UserID, ui.AuthProvider, ui.AuthProviderUserID, ui.CreatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, id)
}

func (f *UserIdentityFilter) buildWhereClause() (clause string, values []any) {
	if f.UserID != 0 {
		clause += " AND user_id = ?"

		values = append(values, f.UserID)
	}

	if f.AuthProvider != 0 {
		clause += " AND auth_provider = ?"

		values = append(values, f.AuthProvider)
	}

	if f.AuthProviderUserID != "" {
		clause += " AND auth_provider_user_id = ?"

		values = append(values, f.AuthProviderUserID)
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
