package handler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSONRefusesAHugeBody(t *testing.T) {
	body := `{"email":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	var v struct {
		Email string `json:"email"`
	}
	if err := readJSON(httptest.NewRequest("POST", "/", strings.NewReader(body)), &v); err == nil {
		t.Error("a body over the limit must be refused")
	}
}
