package signup

import (
	"context"
	"fmt"
	"net/http"

	"github.com/samber/mo"
	"github.com/samber/mo/result"
)

// Signup is the mo.Result version. It reads as a list of steps:
//
//	Result[validSignup] -> Result[validSignup] -> Result[hashedSignup] -> Result[Account]
//
// This is "railway-oriented programming". The Result rides on the Ok track.
// When a step returns Err, the Result moves to the Err track, and every
// later FlatMap passes it through without running.
//
// Each step changes the value type, so the code uses result.FlatMap (a free
// function). The method r.FlatMap only accepts func(T) Result[T], because
// mo supports Go 1.18, and Go 1.18 has no generic methods. Lesson 06 shows
// how Go 1.27 removes this limit.
func (s Service) Signup(ctx context.Context, req Request) mo.Result[Account] {
	return result.Pipe3(
		validate(req),
		result.FlatMap(s.ensureEmailFree(ctx)),
		result.FlatMap(s.hashPassword),
		result.FlatMap(s.insert(ctx)),
	)
}

// Each step is a small function with one job and one return value.
// You can test each step alone.

func (s Service) ensureEmailFree(ctx context.Context) func(validSignup) mo.Result[validSignup] {
	return func(v validSignup) mo.Result[validSignup] {
		taken, err := s.Accounts.EmailTaken(ctx, v.Email)
		switch {
		case err != nil:
			return mo.Errf[validSignup]("check email: %w", err)
		case taken:
			return mo.Err[validSignup](ErrEmailTaken)
		default:
			return mo.Ok(v)
		}
	}
}

func (s Service) hashPassword(v validSignup) mo.Result[hashedSignup] {
	// mo.TupleToResult adapts any (T, error) call. Map then shapes the value.
	return result.Map(func(hash string) hashedSignup {
		return hashedSignup{Email: v.Email, PasswordHash: hash, Company: v.Company}
	})(mo.TupleToResult(s.Hash(v.Password)).MapErr(wrap[string]("hash password")))
}

func (s Service) insert(ctx context.Context) func(hashedSignup) mo.Result[Account] {
	return func(h hashedSignup) mo.Result[Account] {
		return mo.TupleToResult(s.Accounts.Insert(ctx, Account{
			Email:        h.Email,
			PasswordHash: h.PasswordHash,
			Company:      h.Company,
			CreatedAt:    s.Now(),
		})).MapErr(wrap[Account]("insert account"))
	}
}

// wrap returns a MapErr callback that adds context to an error.
// MapErr runs only on the Err track.
func wrap[T any](msg string) func(error) (T, error) {
	return func(err error) (T, error) {
		var zero T
		return zero, fmt.Errorf("%s: %w", msg, err)
	}
}

// Response is what the HTTP handler writes.
type Response struct {
	Status int
	Body   string
}

// ToResponse collapses the two tracks back into one value with mo.Fold.
// This is the only place that decides on HTTP status codes.
func ToResponse(r mo.Result[Account]) Response {
	return mo.Fold(r,
		func(a Account) Response {
			return Response{http.StatusCreated, "created account " + a.ID}
		},
		func(err error) Response {
			return Response{statusFor(err), err.Error()}
		},
	)
}
