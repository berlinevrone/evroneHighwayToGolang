package repo

import (
	"github.com/google/uuid"
	"time"
)

type Role string

var (
	AdminRole = Role("Admin")
	UserRole  = Role("user")
	GuestRole = Role("guest")
)
var validRoles = map[Role]struct{}{
	AdminRole: {},
	UserRole:  {},
	GuestRole: {},
}

type User struct {
	ID        uuid.UUID
	Name      string
	Email     string
	Role      Role
	CreatedAt time.Time
}
