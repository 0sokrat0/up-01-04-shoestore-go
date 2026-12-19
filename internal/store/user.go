package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Role titles stored in the database.
const (
	RoleAdmin   = "Администратор"
	RoleManager = "Менеджер"
)

// caseSensitiveCollation makes the password comparison case sensitive: the
// database collation ignores case by default.
const caseSensitiveCollation = "Cyrillic_General_CS_AS"

// User is an authorized user of the application.
type User struct {
	ID       int    `json:"id"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

// IsAdmin reports whether the user may change products and orders.
func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }

// CanSearch reports whether the user may search, sort and filter products
// and open the orders.
func (u *User) CanSearch() bool { return u != nil && (u.Role == RoleAdmin || u.Role == RoleManager) }

// Login finds the user with the given login and password.
func (s *Store) Login(ctx context.Context, login, password string) (*User, error) {
	if login == "" || password == "" {
		return nil, inputErrorf("Введите логин и пароль или нажмите «Войти как гость».")
	}
	const query = `
SELECT u.user_id,
       u.surname + ' ' + u.first_name + ISNULL(' ' + u.patronymic, ''),
       r.title
FROM app_user u
JOIN role r ON r.role_id = u.role_id
WHERE u.login = @p1 AND u.password COLLATE ` + caseSensitiveCollation + ` = @p2`

	var user User
	err := s.db.QueryRowContext(ctx, query, login, password).Scan(&user.ID, &user.FullName, &user.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, inputErrorf("Неверный логин или пароль. Проверьте раскладку клавиатуры и регистр букв и повторите ввод.")
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	return &user, nil
}
