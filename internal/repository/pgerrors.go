package repository

import (
	"errors"
	"strings"
)

// PostgreSQL error codes (SQLSTATE) that the repositories translate.
const (
	sqlStateUniqueViolation     = "23505"
	sqlStateForeignKeyViolation = "23503"
)

// sqlState returns the SQLSTATE of a database error, or "" if err has none.
// It asks the error for a SQLState() method instead of importing the driver's
// own error type, so only database/sql is used.
func sqlState(err error) string {
	var se interface{ SQLState() string }
	if errors.As(err, &se) {
		return se.SQLState()
	}
	return ""
}

// isUniqueViolation reports whether err is a violation of the named unique constraint.
func isUniqueViolation(err error, constraint string) bool {
	return err != nil && sqlState(err) == sqlStateUniqueViolation && strings.Contains(err.Error(), constraint)
}

// isForeignKeyViolation reports whether err is a foreign-key violation.
func isForeignKeyViolation(err error) bool {
	return err != nil && sqlState(err) == sqlStateForeignKeyViolation
}

// maxIDAttempts is how many fresh business IDs a repository tries when an
// insert collides with an existing one (about one draw in a billion collides).
const maxIDAttempts = 5
