package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func TestWriteServiceErrorMapsEveryDomainError(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{domain.ErrInvalidInput, http.StatusBadRequest},
		{domain.ErrInvalidCode, http.StatusBadRequest},
		{domain.ErrInvalidTransition, http.StatusBadRequest},
		{domain.ErrEmailTaken, http.StatusConflict},
		{domain.ErrUsernameTaken, http.StatusConflict},
		{domain.ErrConflict, http.StatusConflict},
		{domain.ErrInvalidCredentials, http.StatusUnauthorized},
		{domain.ErrUnauthorized, http.StatusUnauthorized},
		{domain.ErrNotConfirmed, http.StatusForbidden},
		{domain.ErrNotFound, http.StatusNotFound},
		{errors.New("database exploded"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.err.Error(), func(t *testing.T) {
			rec := httptest.NewRecorder()
			// Errors reach the handler wrapped with context, so the mapping must see through the wrapping.
			writeServiceError(rec, fmt.Errorf("while doing something: %w", tc.err))
			if rec.Code != tc.want {
				t.Errorf("status: got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestWriteServiceErrorHidesUnexpectedErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	writeServiceError(rec, errors.New("pq: relation orders does not exist"))
	if strings.Contains(rec.Body.String(), "relation") {
		t.Errorf("an internal error must not reach the client: %s", rec.Body.String())
	}
}
