package ratelimit

import (
	"math"
	"time"
)

// Limiter is the "before" version: state that a method changes in place.
// It is simple and fast. It is also the right default in Go.
type Limiter struct {
	Policy Policy
	Bucket Bucket
}

// Allow refills the bucket, then tries to take the cost.
func (l *Limiter) Allow(r Request) Decision {
	elapsed := r.At.Sub(l.Bucket.Last).Seconds()
	if elapsed > 0 {
		l.Bucket.Tokens = math.Min(l.Policy.Capacity, l.Bucket.Tokens+elapsed*l.Policy.RefillPerSec)
		l.Bucket.Last = r.At
	}
	if l.Bucket.Tokens >= r.Cost {
		l.Bucket.Tokens -= r.Cost
		return Decision{Allowed: true, Remaining: l.Bucket.Tokens}
	}
	missing := r.Cost - l.Bucket.Tokens
	wait := time.Duration(missing / l.Policy.RefillPerSec * float64(time.Second))
	return Decision{Allowed: false, Remaining: l.Bucket.Tokens, RetryAfter: wait}
}
