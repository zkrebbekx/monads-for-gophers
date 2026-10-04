package dashboard

import (
	"context"
	"fmt"
	"sync"
)

// ViewBefore is the "before" shape: plain values plus a flag for each
// optional widget.
type ViewBefore struct {
	Usage       Usage
	Billing     Billing
	Activity    []string
	HasActivity bool
}

// LoadBefore uses sync.WaitGroup (Go 1.25+ wg.Go).
//
// It is correct, but each call needs a value variable and an error variable
// that live outside the goroutine. The fallback logic for billing sits far
// from the billing call, after wg.Wait().
func LoadBefore(ctx context.Context, src Sources, tenantID string) (ViewBefore, error) {
	var (
		wg                        sync.WaitGroup
		usage                     Usage
		billing                   Billing
		activity                  []string
		usageErr, billErr, actErr error
	)
	wg.Go(func() { usage, usageErr = src.Usage(ctx, tenantID) })
	wg.Go(func() { billing, billErr = src.Billing(ctx, tenantID) })
	wg.Go(func() { activity, actErr = src.Activity(ctx, tenantID) })
	wg.Wait()

	if usageErr != nil {
		return ViewBefore{}, fmt.Errorf("%w: usage: %w", ErrUnavailable, usageErr)
	}
	if billErr != nil {
		cached, err := src.CachedBilling(tenantID)
		if err != nil {
			return ViewBefore{}, fmt.Errorf("%w: billing: %w", ErrUnavailable, err)
		}
		cached.Stale = true
		billing = cached
	}
	return ViewBefore{Usage: usage, Billing: billing, Activity: activity, HasActivity: actErr == nil}, nil
}
