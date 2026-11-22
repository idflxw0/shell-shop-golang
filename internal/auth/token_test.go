package auth

import (
	"bytes"
	"testing"
)

func TestNewSessionToken(t *testing.T) {
	token1, hash1, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	token2, _, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}

	if token1 == token2 {
		t.Error("two tokens must differ")
	}
	if len(hash1) != 32 {
		t.Errorf("hash length: got %d, want 32", len(hash1))
	}
	if !bytes.Equal(hash1, HashToken(token1)) {
		t.Error("the returned hash must equal HashToken(token)")
	}
}
