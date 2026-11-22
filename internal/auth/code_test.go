package auth

import (
	"bytes"
	"regexp"
	"testing"
)

func TestNewVerificationCode(t *testing.T) {
	code, hash, err := NewVerificationCode()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d{6}$`).MatchString(code) {
		t.Errorf("code %q is not 6 digits", code)
	}
	if !bytes.Equal(hash, HashCode(code)) {
		t.Error("the returned hash must equal HashCode(code)")
	}
}

func TestCodeMatches(t *testing.T) {
	code, hash, err := NewVerificationCode()
	if err != nil {
		t.Fatal(err)
	}
	if !CodeMatches(code, hash) {
		t.Error("the right code must match its hash")
	}
	if CodeMatches("000000x", hash) || CodeMatches("", hash) {
		t.Error("a wrong code must not match")
	}
	if CodeMatches(code, nil) {
		t.Error("an empty hash must not match")
	}
}
