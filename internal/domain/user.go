package domain

import (
	"time"
)

// Roles of a user.
const (
	RoleClient = "client"
	RoleAdmin  = "admin"
)

// User represents a user of the shop. It never carries the password hash or salt.
type User struct {
	ID        int64
	Username  string
	FirstName string
	LastName  string
	Email     string
	Role      string
	Confirmed bool
	CreatedAt time.Time
}
