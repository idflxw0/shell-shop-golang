package auth

import (
	"bytes"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, salt, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}

	if !VerifyPassword("correct horse", hash, salt) {
		t.Error("the right password should verify")
	}
	if VerifyPassword("wrong password", hash, salt) {
		t.Error("a wrong password must not verify")
	}
}

func TestHashPasswordUsesDifferentSalts(t *testing.T) {
	hash1, salt1, err := HashPassword("same password")
	if err != nil {
		t.Fatal(err)
	}
	hash2, salt2, err := HashPassword("same password")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(salt1, salt2) {
		t.Error("two calls must produce different salts")
	}
	if bytes.Equal(hash1, hash2) {
		t.Error("the same password with different salts must produce different hashes")
	}
}

func TestHashPasswordSizes(t *testing.T) {
	hash, salt, err := HashPassword("anything")
	if err != nil {
		t.Fatal(err)
	}
	if len(salt) != saltLength {
		t.Errorf("salt length: got %d, want %d", len(salt), saltLength)
	}
	if len(hash) != keyLength {
		t.Errorf("hash length: got %d, want %d", len(hash), keyLength)
	}
}
