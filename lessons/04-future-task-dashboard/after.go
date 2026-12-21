package dashboard

import (
	"context"

	"github.com/samber/mo"
)

// View is the "after" shape. The types say what can be missing:
// Activity is an Option, so the template must handle "no activity widget".
type View struct {
	Usage    Usage
	Billing  Billing
	Activity mo.Option[[]string]
}

// Async adapts any (T, error) call into a Future. The call starts now, in
// its own goroutine.
//
// Two rules for a Future callback:
//   - Call resolve or reject exactly once. If you call neither, Collect()
//     waits forever.
//   - A panic in the callback crashes the process, as in any goroutine.
func Async[T any](f func() (T, error)) *mo.Future[T] {
	return mo.NewFuture(func(resolve func(T), reject func(error)) {
		v, err := f()
		if err != nil {
			reject(err)
			return
		}
		resolve(v)
	})
}

// Load starts all three calls, attaches the fallback to the billing call,
// and then collects. The fallback is next to the call that it protects.
//
// Note: mo.Future has no context.Context. Cancel() does not stop a call
// that is in progress. Pass ctx into each call yourself, as below.
func Load(ctx context.Context, src Sources, tenantID string) mo.Result[View] {
	usage := Async(func() (Usage, error) { return src.Usage(ctx, tenantID) })

	billing := Async(func() (Billing, error) { return src.Billing(ctx, tenantID) }).
		Catch(func(error) (Billing, error) {
			b, err := src.CachedBilling(tenantID)
			b.Stale = true
			return b, err
		})

	activity := Async(func() ([]string, error) { return src.Activity(ctx, tenantID) })

	// All three calls run now. Collect them. Each Result() blocks until its
	// Future finishes. The order of the waits does not matter.
	u, b, a := usage.Result(), billing.Result(), activity.Result()

	switch {
	case u.IsError():
		return mo.Errf[View]("%w: usage: %w", ErrUnavailable, u.Error())
	case b.IsError():
		return mo.Errf[View]("%w: billing: %w", ErrUnavailable, b.Error())
	}
	return mo.Ok(View{
		Usage:    u.MustGet(),
		Billing:  b.MustGet(),
		Activity: mo.TupleToOption(a.OrEmpty(), a.IsOk()), // a failed widget becomes None,
	})
}
