# Lesson 05: State — "the step reads and writes state"

## The problem

Each tenant has an API rate limit that their plan buys: a burst size and a
refill rate (a token bucket). For each request, the limiter must:

1. Add the tokens earned since the last request.
2. Take the cost of the request, or reject it with a `Retry-After` value.

Support also wants to answer "why did this customer get HTTP 429
yesterday?" by replaying their traffic log.

## What State is

`mo.State[S, A]` wraps a function `S -> (A, S)`. It takes the current
state, and returns a value and the next state.

A `State` value is a DESCRIPTION. Nothing happens until you call
`Run(start)`. So you can build a large description from small parts, and
run it against any start state, as many times as you like.

## Before (`before.go`)

A `Limiter` struct with a pointer-receiver `Allow` method. It changes the
bucket in place. **This is the right default in Go.**

## After (`after.go`)

- `refill(now)` and `take(cost)` are two small `State` steps.
- `Bind` chains them: "refill, then take". `mo.State` has no bind, so this
  lesson writes it.
- `Traverse` runs a step for each request and threads the state through.
- `Replay` is a pure function: the same policy, start state, and requests
  always give the same decisions.

The test "When the same traffic goes through the before Limiter" proves that
both versions give the same decisions and the same end state.

## Be honest: when is this worth it?

Rarely, in Go. The pointer-receiver version is shorter and faster. Learn
`State` for the IDEA: separate the description of an effect from its
execution. `Task` (lesson 04) uses the same idea for I/O, and that one you
will use often.

## Exercise

Add a daily quota on top of the bucket. Make the state a struct with both
values. Note how `Allow` becomes `Bind(refill, Bind(checkQuota, take))`.
