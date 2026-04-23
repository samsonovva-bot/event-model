package users

import "time"

type Role string

const (
	RoleAdmin     Role = "admin"
	RoleModerator Role = "moderator"
	RoleUser      Role = "user"
)

type User struct {
	ID            int64
	Name          string
	Age           int
	Email         string
	PasswordHash  string
	QuantityEvent int
	Experience    int
	Role          Role
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
