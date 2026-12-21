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

// Errors that this file's tests inject.
var (
	errCacheMiss    = errors.New("cache miss")
	errCardDeclined = errors.New("card_declined")
)

var errDown = errors.New("service down")

// healthy returns sources whose calls answer at once.
func healthy() Sources {
	return Sources{
		Usage: func(context.Context, string) (Usage, error) {
			return Usage{APICalls: 1200, SeatsInUse: 7}, nil
		},
		Billing: func(context.Context, string) (Billing, error) {
			return Billing{MRRCents: 49900}, nil
		},
		CachedBilling: func(string) (Billing, error) { return Billing{MRRCents: 39900}, nil },
		Activity: func(context.Context, string) ([]string, error) {
			return []string{"ada invited bob"}, nil
		},
	}
}

// errNotConcurrent is the error of a call that waited for the others in
// vain: the calls did not run at the same time.
var errNotConcurrent = errors.New("the other calls never started")

// meeting returns healthy sources whose three calls each wait until all
// three have started. Run one at a time, the first call would wait forever,
// so a guard fails it with errNotConcurrent after a second instead.
func meeting() Sources {
	var started atomic.Int32
	all := make(chan struct{})
	meet := func() error {
		if started.Add(1) == 3 {
			close(all)
		}
		select {
		case <-all:
			return nil
		case <-time.After(time.Second):
			return errNotConcurrent
		}
	}
	src := healthy()
	usage, billing, activity := src.Usage, src.Billing, src.Activity
	src.Usage = func(ctx context.Context, id string) (Usage, error) {
		err := meet()
		if err != nil {
			return Usage{}, err
		}
		return usage(ctx, id)
	}
	src.Billing = func(ctx context.Context, id string) (Billing, error) {
		err := meet()
		if err != nil {
			return Billing{}, err
		}
		return billing(ctx, id)
	}
	src.Activity = func(ctx context.Context, id string) ([]string, error) {
		err := meet()
		if err != nil {
			return nil, err
		}
		return activity(ctx, id)
	}
	return src
}

func TestLoad(t *testing.T) {
	ctx := context.Background()

	Convey("Given three healthy backends whose calls each wait for the other two", t, func() {
		src := meeting()

		Convey("When the dashboard loads", func() {
			view := Load(ctx, src, "acme")

			Convey("Then the calls run at the same time (else each would wait in vain)", func() {
				So(view.IsOk(), ShouldBeTrue)
			})
			Convey("Then every widget has data", func() {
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
			Convey("Then the 'before' version agrees", func() {
				So(err, ShouldBeNil)
				So(before.Billing, ShouldResemble, v.Billing)
			})
		})

		Convey("When the cache is also empty", func() {
			src.CachedBilling = func(string) (Billing, error) { return Billing{}, errCacheMiss }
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
			Convey("Then the backoff doubles between attempts", func() {
				So(waits, ShouldResemble, []time.Duration{100 * time.Millisecond, 200 * time.Millisecond})
			})
			Convey("Then the customer is charged exactly once", func() {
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
			return "", errCardDeclined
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

				Convey("Then each run of the Task runs the work again", func() {
					So(task.ToEither().MustRight(), ShouldEqual, 1)
					So(task.ToEither().MustRight(), ShouldEqual, 2)
				})
			})
		})
	})
}
