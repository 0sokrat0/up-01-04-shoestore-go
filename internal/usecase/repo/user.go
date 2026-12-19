package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

// caseSensitiveCollation makes the password comparison case sensitive: the
// database collation ignores case by default.
const caseSensitiveCollation = "Cyrillic_General_CS_AS"

// UserRepo reads users from the database.
type UserRepo struct {
	db *sql.DB
}

// NewUsers creates the user repository.
func NewUsers(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

// FindByCredentials returns the user with the login and password, or
// entity.ErrNotFound.
func (r *UserRepo) FindByCredentials(ctx context.Context, login, password string) (*entity.User, error) {
	const query = `
SELECT u.user_id,
       u.surname + ' ' + u.first_name + ISNULL(' ' + u.patronymic, ''),
       r.title
FROM app_user u
JOIN role r ON r.role_id = u.role_id
WHERE u.login = @p1 AND u.password COLLATE ` + caseSensitiveCollation + ` = @p2`

	var user entity.User
	err := r.db.QueryRowContext(ctx, query, login, password).Scan(&user.ID, &user.FullName, &user.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	return &user, nil
}
