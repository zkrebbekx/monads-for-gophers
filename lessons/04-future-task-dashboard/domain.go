// Package dashboard shows mo.Future and mo.Task on two SaaS problems:
//
//  1. Fan-out. The tenant dashboard needs data from three services. Call
//     them at the same time, use a cached value if billing is down, and hide
//     a widget if its service fails.
//
//  2. Retry. Charge a card through a flaky payment API. Retry on 503, and
//     send the same idempotency key on every attempt so that the customer
//     is charged exactly once.
//
// The key difference between the two types:
//
//   - A Future is a computation that is ALREADY RUNNING. mo.NewFuture starts
//     a goroutine at once. You can wait for it only one time.
//   - A Task is a RECIPE for a computation. Nothing runs until you call
//     Run(). Each Run() starts a new Future. That makes a Task the right
//     input for a retry loop.
package dashboard

import (
	"context"
	"errors"
)

// Usage comes from the metering service. The dashboard cannot render without it.
type Usage struct {
	APICalls   int
	SeatsInUse int
}

// Billing comes from the billing provider, which is slow and sometimes down.
type Billing struct {
	MRRCents int64
	Stale    bool // true when the value came from the cache
}

// Sources are the three backends. Each one is a plain Go function.
type Sources struct {
	Usage         func(ctx context.Context, tenantID string) (Usage, error)
	Billing       func(ctx context.Context, tenantID string) (Billing, error)
	CachedBilling func(tenantID string) (Billing, error)
	Activity      func(ctx context.Context, tenantID string) ([]string, error)
}

// ErrUnavailable is returned when the dashboard cannot render at all.
var ErrUnavailable = errors.New("dashboard unavailable")
