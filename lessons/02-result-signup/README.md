# Lesson 02: Result — "the step can fail"

## The problem

A signup endpoint runs four steps:

1. Validate the request.
2. Check that no account uses the email.
3. Hash the password.
4. Insert the account.

Each step can fail. Some failures are the user's fault (HTTP 409, 422). Some
are the platform's fault (HTTP 500). The type of the value changes at each
step: `Request` → `validSignup` → `hashedSignup` → `Account`.

## Three versions

| File | Style |
|------|-------|
| `before.go` | `if err != nil { return Account{}, err }` after each step |
| `after.go` | `result.Pipe3` + `result.FlatMap`: a list of steps |
| `after_do.go` | `mo.Do` + `.MustGet()`: looks like plain Go, but see the warning |

The tests run all three versions against the same cases.

## Read `after.go` like this

```go
result.Pipe3(
    validate(req),                          // Result[validSignup]
    result.FlatMap(s.ensureEmailFree(ctx)), // Result[validSignup]
    result.FlatMap(s.hashPassword),         // Result[hashedSignup]
    result.FlatMap(s.insert(ctx)),          // Result[Account]
)
```

Each line is one step. If a step returns `Err`, the later steps do not run.
The test "When the database fails during the email check" proves that the
hash function is never called.

`ToResponse` uses `mo.Fold` to collapse the `Result` into an HTTP response.
That is the ONLY place that knows about status codes.

## Validation is not a pipeline

`Result` stops at the first error. That is correct for "check, then hash,
then insert". It is wrong for a form: the user wants all problems at once.
So `validate` collects every field error with `errors.Join`, and only then
makes one `Result`. Know which behaviour you need.

## `mo.Do` is the closest thing to Rust's `?`

```go
mo.Do(func() Account {
    v := validate(req).MustGet()   // on Err: panic, and mo.Do recovers it
    ...
})
```

It reads well. But `mo.Do` recovers EVERY panic, so a real bug (a nil
pointer) becomes a quiet `Err`. `TestSignupDoSharpEdge` proves it. Use it
only for short blocks.

## What you gain

- The happy path reads as a list. Each step is a small function that you
  can test alone.
- `errors.Is` still works through every version, because the `Result` keeps
  the original error.

## What it costs

- The steps that need `ctx` become functions that return functions.
- For two steps, `if err != nil` is shorter and clearer.
- `result.Pipe3` has a fixed arity. Lesson 06 removes this limit.
