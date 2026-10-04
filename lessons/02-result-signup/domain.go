// Package signup shows mo.Result on a SaaS signup flow:
//
//	validate request -> check the email is free -> hash password -> insert account
//
// Every step can fail. Some failures are the user's fault (HTTP 4xx), and
// some are the platform's fault (HTTP 5xx).
//
// The package has three versions of the same flow:
//
//   - before.go:      plain Go with "if err != nil".
//   - after.go:       mo.Result with result.Pipe and result.FlatMap.
//   - after_do.go:    mo.Do, which reads like plain Go but has a sharp edge.
package signup

import (
	"context"
	"errors"
	"time"
)

// Sentinel errors. errors.Is works on them through every version.
var (
	ErrInvalidEmail   = errors.New("email is not valid")
	ErrWeakPassword   = errors.New("password must have 12 or more characters")
	ErrDisposable     = errors.New("disposable email domains are not allowed")
	ErrEmailTaken     = errors.New("an account with this email exists")
	ErrMissingCompany = errors.New("company name is required")
)

// Request is the JSON body of POST /signup.
type Request struct {
	Email    string
	Password string
	Company  string
}

// validSignup is a Request that passed validation.
// The type change tells later steps that validation already happened.
type validSignup struct {
	Email    string
	Password string
	Company  string
}

// hashedSignup holds a password hash. The plain-text password is gone.
type hashedSignup struct {
	Email        string
	PasswordHash string
	Company      string
}

// Account is the row that the store writes.
type Account struct {
	ID           string
	Email        string
	PasswordHash string
	Company      string
	CreatedAt    time.Time
}

// Accounts is the persistence port.
type Accounts interface {
	EmailTaken(ctx context.Context, email string) (bool, error)
	Insert(ctx context.Context, a Account) (Account, error)
}

// Hasher hashes a password. In production, use bcrypt or argon2id.
type Hasher func(password string) (string, error)

// Service holds the dependencies of the signup flow.
type Service struct {
	Accounts Accounts
	Hash     Hasher
	Now      func() time.Time
}
