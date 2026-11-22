package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"math/big"
)

// NewVerificationCode returns a random 6-digit code for the user and its hash for the database.
func NewVerificationCode() (code string, hash []byte, err error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", nil, err
	}
	code = fmt.Sprintf("%06d", n.Int64())
	return code, HashCode(code), nil
}

// HashCode returns the hash stored in the database for a verification code.
func HashCode(code string) []byte {
	sum := sha256.Sum256([]byte(code))
	return sum[:]
}

// CodeMatches reports whether code hashes to the stored hash. The comparison
// takes the same time whatever the input, so it cannot leak how many bytes matched.
func CodeMatches(code string, hash []byte) bool {
	return subtle.ConstantTimeCompare(HashCode(code), hash) == 1
}
