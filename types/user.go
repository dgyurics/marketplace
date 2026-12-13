package types

import (
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        *string   `json:"email,omitempty"`
	Password     *string   `json:"-"`
	PasswordHash *string   `json:"-"`
	Role         Role      `json:"role"`
	Verified     bool      `json:"verified"`
	UpdatedAt    time.Time `json:"updated_at"`
	CreatedAt    time.Time `json:"created_at"`
}

type Role string

const (
	RoleGuest  Role = "guest"
	RoleUser   Role = "user"
	RoleMember Role = "member"
	RoleStaff  Role = "staff"
	RoleAdmin  Role = "admin"
)

var hierarchy = map[Role]int{
	RoleGuest:  0,
	RoleUser:   1,
	RoleMember: 2,
	RoleStaff:  3,
	RoleAdmin:  4,
}

func (u *User) HasMinimumRole(role Role) bool {
	return u != nil && hierarchy[Role(u.Role)] >= hierarchy[role]
}
