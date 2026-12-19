// Package entity holds the business objects of the shop. It depends on
// nothing else in the project.
package entity

// Role titles stored in the database.
const (
	RoleAdmin   = "Администратор"
	RoleManager = "Менеджер"
)

// User is an authorized user of the application. A nil *User is a guest.
type User struct {
	ID       int
	FullName string
	Role     string
}

// IsAdmin reports whether the user may change products and orders.
func (u *User) IsAdmin() bool { return u != nil && u.Role == RoleAdmin }

// CanSearch reports whether the user may search, sort and filter products
// and open the orders.
func (u *User) CanSearch() bool { return u != nil && (u.Role == RoleAdmin || u.Role == RoleManager) }
