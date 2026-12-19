// Package entity holds the business objects of the shop. It depends on
// nothing else in the project.
package entity

const (
	RoleAdmin   = "Администратор"
	RoleManager = "Менеджер"
)

type User struct {
	ID       int
	FullName string
	Role     string
}

func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }

func (u *User) CanSearch() bool { return u != nil && (u.Role == RoleAdmin || u.Role == RoleManager) }
