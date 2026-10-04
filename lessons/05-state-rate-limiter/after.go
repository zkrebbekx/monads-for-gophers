package ratelimit

import (
	"math"
	"time"

	"github.com/samber/mo"
)

// mo.State gives you NewState, Run, Get, Put, and Modify. It does NOT give
// you a way to chain two States, where the second State depends on the
// value of the first. That operation is "bind" (FlatMap). Without bind,
// State is not a usable monad, so this file adds it.
//
// Bind cannot be a method on mo.State: Go does not let you add methods to a
// type from another package, even in Go 1.27. Lesson 06 shows the wrapper
// type that makes it a method.

// Bind runs m, gives its value to f, and runs the State that f returns,
// with the state that m left behind.
func Bind[S, A, B any](m mo.State[S, A], f func(A) mo.State[S, B]) mo.State[S, B] {
	return mo.NewState(func(s S) (B, S) {
		a, next := m.Run(s)
		return f(a).Run(next)
	})
}

// Traverse runs f for each item, in order, threading the state through all
// of them, and collects the values.
func Traverse[S, A, B any](items []A, f func(A) mo.State[S, B]) mo.State[S, []B] {
	return mo.NewState(func(s S) ([]B, S) {
		out := make([]B, 0, len(items))
		for _, it := range items {
			var b B
			b, s = f(it).Run(s)
			out = append(out, b)
		}
		return out, s
	})
}

// refill adds the tokens earned since the last refill. Its value is unused.
func (p Policy) refill(now time.Time) mo.State[Bucket, struct{}] {
	return mo.NewState(func(b Bucket) (struct{}, Bucket) {
		if elapsed := now.Sub(b.Last).Seconds(); elapsed > 0 {
			b.Tokens = math.Min(p.Capacity, b.Tokens+elapsed*p.RefillPerSec)
			b.Last = now
		}
		return struct{}{}, b
	})
}

// take tries to remove cost tokens, and reports the decision.
func (p Policy) take(cost float64) mo.State[Bucket, Decision] {
	return mo.NewState(func(b Bucket) (Decision, Bucket) {
		if b.Tokens >= cost {
			b.Tokens -= cost
			return Decision{Allowed: true, Remaining: b.Tokens}, b
		}
		wait := time.Duration((cost - b.Tokens) / p.RefillPerSec * float64(time.Second))
		return Decision{Allowed: false, Remaining: b.Tokens, RetryAfter: wait}, b
	})
}

// Allow is "refill, then take", built from the two small steps with Bind.
// It does not run anything. It returns a description.
func (p Policy) Allow(r Request) mo.State[Bucket, Decision] {
	return Bind(p.refill(r.At), func(struct{}) mo.State[Bucket, Decision] {
		return p.take(r.Cost)
	})
}

// Replay decides a whole stream of requests. It is a pure function:
// the same policy, start state, and requests always give the same output.
func Replay(p Policy, start Bucket, reqs []Request) ([]Decision, Bucket) {
	return Traverse(reqs, p.Allow).Run(start)
}
