# Lesson 06: Go 1.27 generic methods

## The problem

An inbound webhook (in the style of Stripe or GitHub) has a signature
header:

```
Webhook-Signature: t=1791115200,v1=5257a869e7ec...
```

To accept the request, the receiver runs five steps:

| Step | Type change | Can fail because |
|------|-------------|------------------|
| Parse the header | `string → sigHeader` | the header is malformed |
| Check the timestamp | `sigHeader → sigHeader` | it is too old (a replay attack) |
| Decode the hex signature | `string → []byte` | it is not hex |
| Compare the HMAC | `[]byte → signed` | the body changed |
| Decode the JSON | `signed → Event` | the body is not JSON |

Every step changes the type, and every step can fail. Before Go 1.27, that
is the worst case for `mo`.

## Why: methods could not have type parameters

`mo` supports Go 1.18. Before Go 1.27, this was not legal Go:

```go
func (r Result[T]) Then[U any](f func(T) (U, error)) Result[U]
```

So `mo` methods cannot change the type, and you use free functions instead.
`verify_mo.go` shows the cost:

- Every step sits inside `result.FlatMap(lift(...))`.
- `result.Pipe3` has a fixed arity.
- You read the code inside out.

## The Go 1.27 version

Go 1.27 allows type parameters on methods. You cannot add methods to `mo`'s
types from outside the `mo` package, so [`fluent`](fluent/fluent.go) defines
wrapper types that embed them. `verify_fluent.go` then reads top to bottom:

```go
fluent.Try(parseHeader(header)).
    Then(fresh(now)).
    AndThen(func(h sigHeader) mo.Result[signed] {
        return fluent.Ok(h.SigHex).
            Then(hex.DecodeString). // standard library, no adapter
            Then(matches(secret, h.Timestamp, body)).
            Unwrap()
    }).
    Then(decodeEvent)
```

`Then` accepts the normal Go shape `func(T) (U, error)`. So
`strconv.Atoi`, `hex.DecodeString`, `url.Parse`, and your own functions plug
in with no adapter.

The tests run both versions against six cases and prove that they give
identical results.

## The `fluent` package

| Type | Methods added with Go 1.27 |
|------|----------------------------|
| `fluent.Result[T]` | `Map[U]`, `Then[U]`, `AndThen[U]` |
| `fluent.Option[T]` | `Map[U]`, `Lookup[U]` |
| `fluent.State[S, A]` | `Bind[B]` |

Each type embeds the `mo` type, so every `mo` method still works.
`Unwrap()` returns the plain `mo` value.

## What Go 1.27 still cannot do

An **interface** method cannot have type parameters. This fails with
`interface method must have no type parameters`:

```go
type Monad[T any] interface {
    FlatMap[U any](func(T) Monad[U]) Monad[U]
}
```

So Go still has no single `Monad` interface, and you cannot write one
function that works for every monad. In practice, this is not a problem:
you work with concrete types.

## Tooling note

A `gofmt`, `gopls`, or linter that was built with Go 1.26 or older rejects
this code with `method must have no type parameters`. Use `go fmt` from the
Go 1.27 toolchain, and rebuild your editor tools with Go 1.27.
