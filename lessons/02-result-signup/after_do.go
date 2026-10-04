package signup

import (
	"context"

	"github.com/samber/mo"
)

// SignupDo is the mo.Do version. It is the nearest thing Go has to Haskell
// "do notation" or Rust's "?" operator.
//
// Inside mo.Do, MustGet() returns the value on the Ok track. On the Err
// track it panics, and mo.Do recovers the panic and returns it as an Err.
//
// SHARP EDGE: mo.Do recovers EVERY panic, not only the panics from MustGet.
// A nil-map write or a nil-pointer dereference in your own code also becomes
// a quiet Err instead of a crash. TestSignupDo shows this. Use mo.Do only
// for short blocks that hold no other logic.
func (s Service) SignupDo(ctx context.Context, req Request) mo.Result[Account] {
	return mo.Do(func() Account {
		v := validate(req).MustGet()
		v = s.ensureEmailFree(ctx)(v).MustGet()
		h := s.hashPassword(v).MustGet()
		return s.insert(ctx)(h).MustGet()
	})
}
