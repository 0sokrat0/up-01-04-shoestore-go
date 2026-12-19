// Package user reads application users from PostgreSQL.
package user

import (
	"context"
	"errors"
	"fmt"

	"shoestore/internal/entity"
	"shoestore/internal/repo/persistent/user/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Users struct{ DB *pgxpool.Pool }

func (r Users) FindByCredentials(ctx context.Context, login, password string) (*entity.User, error) {
	row, err := db.New(r.DB).FindByCredentials(ctx, db.FindByCredentialsParams{Login: login, Password: password})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	return &entity.User{ID: int(row.UserID), FullName: row.FullName, Role: row.Role}, nil
}
