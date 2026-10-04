# Lesson 03: Either — "one of two VALID outcomes"

## The problem

"Can this tenant use SSO?" has two correct answers:

- **Yes:** a `Grant`, with a reason for the audit log.
- **No:** a `Paywall`, with the plan to sell and an upgrade link.

The "no" is not a failure. It is a sales opportunity. The API must return
HTTP 402 with a call to action, not HTTP 500.

The second problem: the billing provider sends webhooks of several types.
The handler must do the right thing for each type, and must not forget a
type.

## Before (`before.go`)

The "before" code returns `(Grant, error)` and hides the paywall inside a
custom error type. Then:

- The caller needs `errors.As` to get the plan to sell.
- Every middleware that logs errors now logs a normal business event as a
  failure, and maybe pages someone.

## After (`after.go`, `webhooks.go`)

`Check` returns `mo.Either[Paywall, Grant]`. The signature says everything.

`InviteMember` chains two checks with different `Left` types. It converts
both to one `Upsell` type with `either.MapLeft`, and then chains them with
`either.FlatMapRight`. The SSO check runs only if a seat is free.

`DecodeBillingEvent` returns `mo.Result[mo.Either3[InvoicePaid, PaymentFailed, SubscriptionCanceled]]`.
Read it as two questions:

1. `Result`: did decoding work?
2. `Either3`: which event is it?

`Fold3` takes one function per event type. If you add a fourth event, the
type becomes an `Either4`, and every `Fold3` call stops compiling. A
`switch` statement gives you no such check.

## Rule of thumb

| The other outcome is... | Use |
|------------------------|-----|
| a failure | `Result[T]` |
| a valid outcome with its own data | `Either[L, R]` |
| one of N valid outcomes | `Either3` ... `Either5` |

## What it costs

- `mo.Right[Paywall](grant)` and `mo.Left[Paywall, Grant](p)` need explicit
  type arguments. Go cannot infer the other side.
- `Either3.Match` must return an `Either3`, so you write `Fold3` yourself.
