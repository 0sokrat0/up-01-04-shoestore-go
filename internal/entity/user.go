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
