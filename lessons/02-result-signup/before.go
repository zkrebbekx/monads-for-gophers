package signup

import (
	"context"
	"fmt"
)

// SignupBefore is the idiomatic Go version.
//
// It is correct and clear. Note the shape: each step is two lines of work
// and three lines of "if err != nil { return ..., err }". The happy path
// and the error path are mixed together.
func (s Service) SignupBefore(ctx context.Context, req Request) (Account, error) {
	v, err := validate(req).Get()
	if err != nil {
		return Account{}, err
	}

	taken, err := s.Accounts.EmailTaken(ctx, v.Email)
	if err != nil {
		return Account{}, fmt.Errorf("check email: %w", err)
	}
	if taken {
		return Account{}, ErrEmailTaken
	}

	hash, err := s.Hash(v.Password)
	if err != nil {
		return Account{}, fmt.Errorf("hash password: %w", err)
	}

	acct, err := s.Accounts.Insert(ctx, Account{
		Email:        v.Email,
		PasswordHash: hash,
		Company:      v.Company,
		CreatedAt:    s.Now(),
	})
	if err != nil {
		return Account{}, fmt.Errorf("insert account: %w", err)
	}
	return acct, nil
}
