package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
)

const (
	pbkdf2Iters = 210_000
	saltLength  = 16
	keyLength   = 32
)

// HashPassword derives a salted hash from a password. Store both values.
func HashPassword(password string) (hash, salt []byte, err error) {
	salt = make([]byte, saltLength)
	if _, err = rand.Read(salt); err != nil {
		return nil, nil, err
	}

	hash, err = pbkdf2.Key(sha256.New, password, salt, pbkdf2Iters, keyLength)
	if err != nil {
		return nil, nil, err
	}
	return hash, salt, nil
}

// VerifyPassword reports whether the password matches the stored hash and salt.
func VerifyPassword(password string, hash, salt []byte) bool {
	derived, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iters, keyLength)
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(derived, hash) == 1
}
