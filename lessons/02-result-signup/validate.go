package signup

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/samber/mo"
)

// disposableDomains returns the email domains that signup refuses.
func disposableDomains() map[string]bool {
	return map[string]bool{
		"mailinator.com":   true,
		"10minutemail.com": true,
	}
}

// validate checks every field and reports ALL problems at once.
//
// This is an important design point: Result is fail-fast. The first Err
// stops the pipeline. That is correct for "insert, then charge, then email".
// It is bad for a form, because the user wants to see every problem in one
// response. So this function collects the errors with errors.Join, and only
// then converts the outcome to one Result.
func validate(req Request) mo.Result[validSignup] {
	var problems []error

	email := strings.ToLower(strings.TrimSpace(req.Email))
	addr, err := mail.ParseAddress(email)
	switch {
	case err != nil || addr.Address != email:
		problems = append(problems, ErrInvalidEmail)
	case disposableDomains()[email[strings.LastIndex(email, "@")+1:]]:
		problems = append(problems, ErrDisposable)
	}

	if len(req.Password) < 12 {
		problems = append(problems, ErrWeakPassword)
	}
	company := strings.TrimSpace(req.Company)
	if company == "" {
		problems = append(problems, ErrMissingCompany)
	}

	if len(problems) > 0 {
		return mo.Err[validSignup](errors.Join(problems...))
	}
	return mo.Ok(validSignup{Email: email, Password: req.Password, Company: company})
}
