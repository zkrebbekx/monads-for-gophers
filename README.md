# Monads for Gophers

Learn monads in Go with [`samber/mo`](https://github.com/samber/mo), through
six problems that real SaaS back ends have.

Each lesson solves one problem two times:

- `before.go` uses plain, idiomatic Go.
- `after.go` uses `mo`.

The tests run both versions against the same cases, and prove that they
give the same answers. So you can compare the code, line for line, and know
that the comparison is fair.

The repository uses **Go 1.27**. Go 1.27 adds generic methods, and
[lesson 06](lessons/06-go127-fluent) shows what that changes for monads.

## Start here: what is a monad?

A monad is a **box with a rule for chaining**.

- The **box** holds a value plus a context. The context is a fact about the
  value: "it can be missing", "it can be an error", "it arrives later",
  "it changes some state".
- The **rule** is `FlatMap` (also called "bind", or `>>=`). You give
  `FlatMap` a function for the happy path. The box handles the context.

For example, `mo.Result[T]` holds a `T` or an `error`. When you chain five
steps with `FlatMap`, you write only the happy path. If step 2 fails, the
box skips steps 3, 4, and 5, and carries the error to the end. You write no
`if err != nil` between the steps.

That is all. Each monad in this repo is the same idea with a different
context. Read [docs/concepts.md](docs/concepts.md) for the full picture,
with types.

## The lessons

Do the lessons in order. Each lesson has its own README.

| # | Monad | Context | SaaS problem |
|---|-------|---------|--------------|
| [01](lessons/01-option-tenant-settings) | `Option[T]` | The value can be missing | Resolve settings through user → tenant → plan overrides. Map a custom domain to white-label branding. |
| [02](lessons/02-result-signup) | `Result[T]` | The step can fail | A signup pipeline: validate → check email → hash → insert. Map errors to HTTP codes in one place. |
| [03](lessons/03-either-entitlements) | `Either[L, R]`, `Either3` | One of two (or three) VALID outcomes | Feature gating that returns a paywall, not an error. Route billing webhooks with a compile-time check for every event type. |
| [04](lessons/04-future-task-dashboard) | `Future[T]`, `Task[T]` | The value arrives later | Load a dashboard from three services at the same time, with a cache fallback. Retry a card charge with one idempotency key. |
| [05](lessons/05-state-rate-limiter) | `State[S, A]` | The step reads and writes state | A per-tenant token-bucket rate limiter as a pure function. Replay traffic in a test. |
| [06](lessons/06-go127-fluent) | All of them | — | Go 1.27 generic methods: verify a signed webhook as a left-to-right chain, `Ok(x).Then(f).Then(g)`. |

The [laws](laws) package tests the three monad laws on `mo.Option` and
`mo.Result`, and explains why they make refactoring safe.

## Run it

You need Go 1.27 or later. If your local Go is older, the `go` command
downloads Go 1.27 for you (the `go` line in `go.mod` asks for it).

```sh
go run ./cmd/tour   # run one scenario from each lesson
go test ./...       # run every lesson's tests
```

The tests use [goconvey](https://github.com/smartystreets/goconvey) in a
Given / When / Then style, so each test reads as a specification.

## The Go 1.27 difference, in one example

`mo` supports Go 1.18. Before Go 1.27, a method could not have its own type
parameters. So `mo.Result[T].Map` must return the same `T`. To change the
type, you use free functions, and you read the code inside out:

```go
// Plain mo: free functions in a fixed-arity Pipe.
result.Pipe3(
    mo.TupleToResult(parseHeader(h)),
    result.FlatMap(lift(fresh(now))),
    result.FlatMap(checkSignature),
    result.FlatMap(lift(decodeEvent)),
)
```

Go 1.27 allows a method like `func (r Result[T]) Then[U any](f func(T) (U, error)) Result[U]`.
So the same pipeline reads top to bottom, and standard-library functions
plug in with no adapter:

```go
// Go 1.27: a chain of generic methods.
fluent.Try(parseHeader(h)).
    Then(fresh(now)).
    AndThen(checkSignature).
    Then(decodeEvent)

fluent.Ok("42").Then(strconv.Atoi) // Result[string] -> Result[int]
```

You cannot add methods to a type from another package, so lesson 06 builds
a small [`fluent`](lessons/06-go127-fluent/fluent/fluent.go) package that
embeds the `mo` types. Go 1.27 still does not allow a type parameter on an
**interface** method, so Go still has no single `Monad` interface.

## When NOT to use a monad

Be honest with yourself. A monad is a tool, not a style.

- **Use plain `if err != nil`** for two or three steps. It is the idiom that
  every Go reader knows.
- **Use a struct with a pointer method** for in-memory state. Lesson 05
  shows `State` for the concept, and its README says so.
- **Use `golang.org/x/sync/errgroup`** for "run N things, stop at the first
  error". `Future` is better only when each result needs its own fallback.

A monad earns its place when:

- A pipeline has many steps, and each step changes the type.
- An outcome has more than "value or error" (lesson 03).
- A value can be missing, and you want the compiler to force a check
  (lesson 01).
- You want to describe work now and run it later, or run it again
  (lesson 04, `Task`).

## Sharp edges

`mo` has some behaviours that can surprise you. The tests in this repo prove
each one. Read [docs/gotchas.md](docs/gotchas.md) before you use `mo` in
production.

## License

MIT
