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

type UserStore interface {
	Index(ctx *gofr.Context, filter *UserFilter, limit, offset int) ([]*User, error)
	Count(ctx *gofr.Context, filter *UserFilter) (int, error)
	Retrieve(ctx *gofr.Context, id int) (*User, error)
	Create(ctx *gofr.Context, user *User) (*User, error)
	Update(ctx *gofr.Context, id int, user *User) (*User, error)
	Delete(ctx *gofr.Context, id int) error
}

type User struct {
	ID        int
	Name      string
	UserName  string
	Password  string
	Email     sql.NullString
	Role      Role
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserFilter struct {
	UserName string
	Email    string
}

type userStore struct{}

func NewUserStore() *userStore {
	return &userStore{}
}

func (*userStore) Index(ctx *gofr.Context, filter *UserFilter, limit, offset int) ([]*User, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT id, name, username, password, email, role, created_at, updated_at
              FROM users %s`

	if limit > 0 {
		query += " LIMIT ? OFFSET ?"

		values = append(values, limit, offset)
	}

	rows, err := ctx.SQL.QueryContext(ctx, fmt.Sprintf(query, whereClause), values...)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	defer rows.Close()

	var users []*User

	for rows.Next() {
		var u User

		err = rows.Scan(&u.ID, &u.Name, &u.UserName, &u.Password, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, datasource.ErrorDB{Err: err}
		}

		users = append(users, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return users, nil
}

func (*userStore) Count(ctx *gofr.Context, filter *UserFilter) (int, error) {
	whereClause, values := filter.buildWhereClause()

	query := `SELECT COUNT(*) FROM users %s`

	var count int

	err := ctx.SQL.QueryRowContext(ctx, fmt.Sprintf(query, whereClause), values...).Scan(&count)
	if err != nil {
		return 0, datasource.ErrorDB{Err: err}
	}

	return count, nil
}

func (*userStore) Retrieve(ctx *gofr.Context, id int) (*User, error) {
	var u User

	query := `SELECT id, name, username, password, email, role, created_at, updated_at
              FROM users WHERE id = ?`

	err := ctx.SQL.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Name, &u.UserName, &u.Password, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, http.ErrorEntityNotFound{Name: "users", Value: strconv.Itoa(id)}
		}

		return nil, datasource.ErrorDB{Err: err}
	}

	return &u, nil
}

func (s *userStore) Create(ctx *gofr.Context, u *User) (*User, error) {
	query := "INSERT INTO users (name, username, password, email, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)"

	result, err := ctx.SQL.ExecContext(ctx, query, u.Name, u.UserName, u.Password, u.Email, u.Role, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, int(id))
}

func (s *userStore) Update(ctx *gofr.Context, id int, u *User) (*User, error) {
	query := `UPDATE users SET name = ?, username = ?, password = ?, email = ?, role = ?, created_at = ?, updated_at = ?
              WHERE id = ?`

	_, err := ctx.SQL.ExecContext(ctx, query, u.Name, u.UserName, u.Password, u.Email, u.Role, u.CreatedAt, u.UpdatedAt, id)
	if err != nil {
		return nil, datasource.ErrorDB{Err: err}
	}

	return s.Retrieve(ctx, id)
}

func (*userStore) Delete(ctx *gofr.Context, id int) error {
	_, err := ctx.SQL.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return datasource.ErrorDB{Err: err}
	}

	return nil
}

func (f *UserFilter) buildWhereClause() (clause string, values []any) {
	if f.UserName != "" {
		clause += " AND username = ?"

		values = append(values, f.UserName)
	}

	if f.Email != "" {
		clause += " AND email = ?"

		values = append(values, f.Email)
	}

	if clause != "" {
		clause = "WHERE" + strings.TrimPrefix(clause, " AND")
	}

	return clause, values
}
