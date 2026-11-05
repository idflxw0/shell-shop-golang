package domain

import (
	"time"
)

// User represents a user in the system.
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
