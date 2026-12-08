package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// writeServiceError turns an error from the service layer into an HTTP response.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrInvalidCode):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrEmailTaken) || errors.Is(err, domain.ErrUsernameTaken) || errors.Is(err, domain.ErrConflict):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials) || errors.Is(err, domain.ErrUnauthorized):
		writeErr(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrPaymentDeclined):
		writeErr(w, http.StatusPaymentRequired, err.Error())
	case errors.Is(err, domain.ErrPaymentUnavailable):
		writeErr(w, http.StatusBadGateway, err.Error())
	case errors.Is(err, domain.ErrNotConfirmed):
		writeErr(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	default:
		log.Printf("internal error: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal server error")
	}
}
