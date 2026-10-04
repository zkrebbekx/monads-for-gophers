// Package ratelimit shows mo.State on a per-tenant API rate limiter
// (a token bucket).
//
// A State[S, A] is a function S -> (A, S). It takes the current state, and
// it returns a value plus the next state. "Running" it means calling that
// function with a start state.
//
// Why bother? Because a State value is a DESCRIPTION of state changes, not
// the changes themselves. You can build a large description from small
// parts, and then run it against any start state. The run is a pure
// function: no clock, no mutex, no shared memory. So you can replay a day of
// production traffic in a unit test and get the same answer every time.
//
// Honest note: in day-to-day Go, a struct with a pointer-receiver method is
// usually the better tool (see before.go). Learn State for the concept.
// The same "describe first, run later" idea is what makes Task and IO useful.
package ratelimit

import "time"

// Bucket is the state: the tokens that remain, and the time of the last refill.
type Bucket struct {
	Tokens float64
	Last   time.Time
}

// Policy is the limit that a plan buys.
type Policy struct {
	Capacity     float64 // the burst size
	RefillPerSec float64 // the sustained rate
}

// Request is one API call. Cost lets an expensive endpoint use more tokens.
type Request struct {
	At   time.Time
	Cost float64
}

// Decision is the outcome for one request.
type Decision struct {
	Allowed    bool
	Remaining  float64       // for the X-RateLimit-Remaining header
	RetryAfter time.Duration // for the Retry-After header, when not allowed
}
