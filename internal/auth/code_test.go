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
