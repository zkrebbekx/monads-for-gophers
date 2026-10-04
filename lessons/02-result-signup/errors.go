package signup

import (
	"errors"
	"net/http"
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrEmailTaken):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidEmail),
		errors.Is(err, ErrWeakPassword),
		errors.Is(err, ErrDisposable),
		errors.Is(err, ErrMissingCompany):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
