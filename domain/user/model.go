package user

import "time"

type Role string

const (
	RoleCustomer Role = "customer"
	RoleOwner    Role = "owner"
)

type User struct {
	ID        int64
	Email     string
	GoogleID  *string
	Role      Role
	CreatedAt time.Time
}