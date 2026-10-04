# Lesson 04: Future and Task — "the value arrives later"

## The problem

The tenant dashboard needs data from three services:

| Service | If it fails |
|---------|-------------|
| Metering (usage) | The dashboard cannot render. |
| Billing provider | Show the cached value, marked stale. |
| Activity feed | Hide the widget. |

Each call takes about 80 ms. In sequence, that is 240 ms. In parallel, it
is 80 ms.

The second problem: charge a card through a payment API that sometimes
returns HTTP 503. Retry with backoff. Send the same idempotency key on every
attempt, so the customer is charged exactly once.

## Future vs Task

This is the most important idea in the lesson.

| | `Future[T]` | `Task[T]` |
|-|-------------|-----------|
| What it is | A computation that is running now | A recipe for a computation |
| Starts | At once, in a goroutine | When you call `Run()` |
| Can run again | No | Yes, each `Run()` starts a new `Future` |
| Use it for | Fan-out | Retry, scheduling, "run later" |

The test "Given a Task and a Future built from the same counter" proves the
difference.

## Before (`before.go`)

`sync.WaitGroup` with `wg.Go` (Go 1.25+). Each call needs a value variable
and an error variable outside the goroutine. The billing fallback is after
`wg.Wait()`, far from the billing call.

## After (`after.go`, `retry.go`)

- `Async` adapts any `(T, error)` call to a `Future`.
- `.Catch(...)` attaches the cache fallback directly to the billing call.
- `Activity` is an `Option` in the view. A failed widget becomes `None`, so
  the template must handle it.
- `Retry` takes a `TaskEither` and runs it again for each attempt.
- `Charge` fixes the idempotency key when it BUILDS the task. Every attempt
  sends the same key.

## What it costs

- `Future` has no `context.Context`. Pass `ctx` into each call yourself.
- A `Future` callback that never calls `resolve` or `reject` blocks
  `Collect()` forever.
- For "run N calls, stop at the first error", `errgroup` is simpler.
