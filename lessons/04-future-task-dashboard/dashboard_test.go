package dashboard

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
)

var errDown = errors.New("service down")

// healthy returns sources where each call takes 50ms.
func healthy() Sources {
	const lag = 50 * time.Millisecond
	return Sources{
		Usage: func(context.Context, string) (Usage, error) {
			time.Sleep(lag)
			return Usage{APICalls: 1200, SeatsInUse: 7}, nil
		},
		Billing: func(context.Context, string) (Billing, error) {
			time.Sleep(lag)
			return Billing{MRRCents: 49900}, nil
		},
		CachedBilling: func(string) (Billing, error) { return Billing{MRRCents: 39900}, nil },
		Activity: func(context.Context, string) ([]string, error) {
			time.Sleep(lag)
			return []string{"ada invited bob"}, nil
		},
	}
}

func TestLoad(t *testing.T) {
	ctx := context.Background()

	Convey("Given three healthy backends that each take 50ms", t, func() {
		src := healthy()

		Convey("When the dashboard loads", func() {
			start := time.Now()
			view := Load(ctx, src, "acme")
			elapsed := time.Since(start)

			Convey("Then the calls run at the same time (total < 150ms)", func() {
				So(elapsed, ShouldBeLessThan, 140*time.Millisecond)
			})
			Convey("And every widget has data", func() {
				v := view.MustGet()
				So(v.Usage.APICalls, ShouldEqual, 1200)
				So(v.Billing, ShouldResemble, Billing{MRRCents: 49900})
				So(v.Activity, ShouldResemble, mo.Some([]string{"ada invited bob"}))
			})
		})
	})

	Convey("Given the billing provider is down", t, func() {
		src := healthy()
		src.Billing = func(context.Context, string) (Billing, error) { return Billing{}, errDown }

		Convey("When the dashboard loads", func() {
			v := Load(ctx, src, "acme").MustGet()
			before, err := LoadBefore(ctx, src, "acme")

			Convey("Then Catch replaces the failure with the cached value, marked stale", func() {
				So(v.Billing, ShouldResemble, Billing{MRRCents: 39900, Stale: true})
			})
			Convey("And the 'before' version agrees", func() {
				So(err, ShouldBeNil)
				So(before.Billing, ShouldResemble, v.Billing)
			})
		})

		Convey("When the cache is also empty", func() {
			src.CachedBilling = func(string) (Billing, error) { return Billing{}, errors.New("cache miss") }
			res := Load(ctx, src, "acme")

			Convey("Then the dashboard is unavailable", func() {
				So(errors.Is(res.Error(), ErrUnavailable), ShouldBeTrue)
			})
		})
	})

	Convey("Given the activity service is down", t, func() {
		src := healthy()
		src.Activity = func(context.Context, string) ([]string, error) { return nil, errDown }

		Convey("When the dashboard loads", func() {
			v := Load(ctx, src, "acme").MustGet()

			Convey("Then the dashboard still renders, without the activity widget", func() {
				So(v.Activity.IsNone(), ShouldBeTrue)
				So(v.Usage.APICalls, ShouldEqual, 1200)
			})
		})
	})

	Convey("Given the usage service is down", t, func() {
		src := healthy()
		src.Usage = func(context.Context, string) (Usage, error) { return Usage{}, errDown }

		Convey("When the dashboard loads", func() {
			res := Load(ctx, src, "acme")

			Convey("Then the whole dashboard is unavailable and the cause is kept", func() {
				So(errors.Is(res.Error(), ErrUnavailable), ShouldBeTrue)
				So(errors.Is(res.Error(), errDown), ShouldBeTrue)
			})
		})
	})
}

// flakyProvider fails with a transient error for the first n calls.
// It records every charge by idempotency key, like a real provider does.
type flakyProvider struct {
	mu       sync.Mutex
	failures int
	calls    atomic.Int32
	charges  map[string]string
}

func (f *flakyProvider) charge(_ context.Context, req ChargeRequest) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := int(f.calls.Add(1))
	if n <= f.failures {
		return "", fmt.Errorf("%w: HTTP 503", ErrTransient)
	}
	if id, seen := f.charges[req.IdempotencyKey]; seen {
		return id, nil // the provider dedupes on the key
	}
	id := fmt.Sprintf("ch_%d", len(f.charges)+1)
	f.charges[req.IdempotencyKey] = id
	return id, nil
}

func TestCharge(t *testing.T) {
	ctx := context.Background()

	Convey("Given a payment API that fails twice with HTTP 503", t, func() {
		api := &flakyProvider{failures: 2, charges: map[string]string{}}
		var waits []time.Duration
		policy := RetryPolicy{
			Attempts: 5,
			Backoff:  ExponentialBackoff(100 * time.Millisecond),
			Sleep:    func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil },
		}

		Convey("When the platform charges the tenant", func() {
			res := Charge(ctx, api.charge, "acme", 4900, "inv_2026_10_acme", policy)

			Convey("Then the Task runs three times and the third run succeeds", func() {
				So(res.MustGet(), ShouldEqual, "ch_1")
				So(api.calls.Load(), ShouldEqual, 3)
			})
			Convey("And the backoff doubles between attempts", func() {
				So(waits, ShouldResemble, []time.Duration{100 * time.Millisecond, 200 * time.Millisecond})
			})
			Convey("And the customer is charged exactly once", func() {
				So(len(api.charges), ShouldEqual, 1)
			})
		})

		Convey("When only two attempts are allowed", func() {
			policy.Attempts = 2
			res := Charge(ctx, api.charge, "acme", 4900, "inv_2026_10_acme", policy)

			Convey("Then the result is an Err that says how many attempts ran", func() {
				So(res.Error().Error(), ShouldEqual, "after 2 attempt(s): transient: HTTP 503")
			})
		})
	})

	Convey("Given a payment API that declines the card", t, func() {
		calls := 0
		api := func(context.Context, ChargeRequest) (string, error) {
			calls++
			return "", errors.New("card_declined")
		}

		Convey("When the platform charges the tenant", func() {
			res := Charge(ctx, api, "acme", 4900, "k", RetryPolicy{Attempts: 5, Backoff: ExponentialBackoff(time.Millisecond), Sleep: SleepCtx})

			Convey("Then it does not retry an error that is not transient", func() {
				So(res.IsError(), ShouldBeTrue)
				So(calls, ShouldEqual, 1)
			})
		})
	})

	Convey("Given a Task and a Future built from the same counter", t, func() {
		var runs atomic.Int32
		work := func() (int32, error) { return runs.Add(1), nil }

		Convey("When the Future is created and nobody waits for it", func() {
			f := Async(work)
			_, _ = f.Collect()

			Convey("Then it ran anyway, because a Future is eager", func() {
				So(runs.Load(), ShouldEqual, 1)
			})
		})

		Convey("When the Task is created and not run", func() {
			task := mo.NewTaskEither(func() *mo.Future[int32] { return Async(work) })

			Convey("Then nothing ran, because a Task is lazy", func() {
				So(runs.Load(), ShouldEqual, 0)

				Convey("And each run of the Task runs the work again", func() {
					So(task.ToEither().MustRight(), ShouldEqual, 1)
					So(task.ToEither().MustRight(), ShouldEqual, 2)
				})
			})
		})
	})
}
