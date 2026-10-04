package dashboard

import (
	"context"
	"errors"
	"time"

	"github.com/samber/mo"
)

// ErrTransient marks an error that a retry can fix (HTTP 503, timeout).
var ErrTransient = errors.New("transient")

// ChargeRequest is a request to the payment provider.
type ChargeRequest struct {
	TenantID       string
	AmountCents    int64
	IdempotencyKey string
}

// PaymentAPI charges a card and returns the charge ID.
type PaymentAPI func(ctx context.Context, req ChargeRequest) (string, error)

// RetryPolicy says how often and how long to retry.
type RetryPolicy struct {
	Attempts int
	Backoff  func(attempt int) time.Duration
	Sleep    func(context.Context, time.Duration) error // inject a fake in tests
}

// Retry runs the task until it succeeds, the error is not transient, or
// the attempts run out.
//
// Retry takes a TaskEither, not a Future. A Future runs one time. A retry
// needs to run the same work again, so it needs the recipe (the Task).
// Each ToEither() call runs the recipe again and waits for the outcome.
func Retry[T any](ctx context.Context, task mo.TaskEither[T], p RetryPolicy) mo.Result[T] {
	for attempt := 1; ; attempt++ {
		outcome := task.ToEither() // Either[error, T]: Left is the failure track
		err, failed := outcome.Left()
		if !failed {
			return mo.Ok(outcome.MustRight())
		}
		if attempt >= p.Attempts || !errors.Is(err, ErrTransient) {
			return mo.Errf[T]("after %d attempt(s): %w", attempt, err)
		}
		if err := p.Sleep(ctx, p.Backoff(attempt)); err != nil {
			return mo.Err[T](err)
		}
	}
}

// Charge describes one charge as a Task and hands it to Retry.
//
// The idempotency key is fixed when the Task is BUILT, not when it RUNS.
// So every attempt sends the same key, and the provider charges once even
// if an attempt succeeded but its response was lost.
func Charge(ctx context.Context, api PaymentAPI, tenantID string, cents int64, key string, p RetryPolicy) mo.Result[string] {
	req := ChargeRequest{TenantID: tenantID, AmountCents: cents, IdempotencyKey: key}

	task := mo.NewTaskEither(func() *mo.Future[string] {
		return Async(func() (string, error) { return api(ctx, req) })
	})
	return Retry(ctx, task, p)
}

// SleepCtx is the production Sleep: it stops early if ctx ends.
func SleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// ExponentialBackoff returns base, 2*base, 4*base, ...
func ExponentialBackoff(base time.Duration) func(int) time.Duration {
	return func(attempt int) time.Duration { return base << (attempt - 1) }
}
