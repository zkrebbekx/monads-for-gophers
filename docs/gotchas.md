# Gotchas in mo v1.17.0

Each item below was checked against the `mo` v1.17.0 source or proved by a
test in this repository.

## 1. Methods cannot change the type

**Problem:** `Result[T].Map`, `Result[T].FlatMap`, `Option[T].FlatMap`, and
`Future[T].Then` all return the SAME type `T`. So
`mo.Ok("42").Map(strconv.Atoi)` does not compile.

**Cause:** `mo` supports Go 1.18, and Go had no generic methods before 1.27.

**Fix:** Use the free functions in `mo/result`, `mo/option`, and
`mo/either`, or use the Go 1.27 wrapper in lesson 06.

## 2. `result.Match` drops the error

**Problem:** The `onError` callback of `result.Match` has the signature
`func() (O, error)`. It does not receive the error. So you cannot log the
error or branch on it.

**Location:** `mo/result/transforms.go`, `func Match`.

**Fix:** Use `mo.Fold(r, onOk, onErr)`. Its `onErr` receives the error.
Lesson 02 (`ToResponse`) does this.

## 3. `mo.Do` recovers every panic

**Problem:** `mo.Do` recovers ANY panic and returns it as an `Err`. A
nil-pointer dereference in your own code becomes a quiet `Err`, not a crash.

**Proof:** `TestSignupDoSharpEdge` in lesson 02. A nil `Accounts` store gives
`Err("runtime error: invalid memory address or nil pointer dereference")`.

**Fix:** Keep `mo.Do` blocks short. Put only `.MustGet()` calls in them.

## 4. `omitzero` drops `Some(0)`

**Problem:** `Option.IsZero` returns true for `None` AND for `Some` of a zero
value. With the Go 1.24+ `omitzero` JSON tag, `Some(0)`, `Some("")`, and
`Some(false)` disappear from the output.

**Proof:** `TestOptionAtTheEdges` in lesson 01.

**Fix:** Do not use `omitzero` on an `Option` whose zero value has a meaning.
Use no tag; `None` then marshals as `null`.

## 5. JSON `null` and a missing field both decode to `None`

**Problem:** `Option.UnmarshalJSON` turns `null` into `None`. A field that is
not in the JSON also stays `None`. So an `Option` cannot model a PATCH
request where `null` means "clear this field" and a missing field means
"do not change it".

**Location:** `mo/option.go`, `func (o *Option[T]) UnmarshalJSON`.

**Fix:** For PATCH, use a dedicated three-state type.

## 6. `Result` is fail-fast

**Problem:** A `FlatMap` chain stops at the first `Err`. For form
validation, the user sees one problem per request.

**Fix:** Collect field errors with `errors.Join`, then wrap the outcome in
one `Result`. Lesson 02 (`validate.go`) does this.

## 7. `mo.State` has no bind

**Problem:** `mo.State` has `Run`, `Get`, `Put`, and `Modify`, but no
`FlatMap`. You cannot chain a step that depends on the value of the previous
step.

**Fix:** Write `Bind` yourself (lesson 05, `after.go`). Lesson 06 shows it as
a method.

## 8. `Future` starts at once and has no context

**Problem 1:** `mo.NewFuture` starts a goroutine immediately. You cannot use
a `Future` to describe work for later, or to retry. Use `Task` for that.

**Problem 2:** `Future` has no `context.Context`. `Cancel()` does not stop a
callback that is running.

**Problem 3:** If a callback calls neither `resolve` nor `reject`,
`Collect()` blocks forever. A panic in a callback crashes the process.

**Fix:** Pass `ctx` into the callback yourself. Use one adapter (`Async` in
lesson 04) that always calls exactly one of `resolve` or `reject`.

## 9. `Either3.Match` must return an `Either3`

**Problem:** `Either3.Match` callbacks must return the same `Either3` type.
You cannot use it to compute a plain value, such as an HTTP response.

**Fix:** Write a `Fold3` function (lesson 03, `webhooks.go`).

## 10. Old Go tools reject generic methods

**Problem:** A `gofmt`, `gopls`, or linter binary that was built with Go 1.26
or older fails on Go 1.27 generic methods with
`method must have no type parameters`.

**Fix:** Use `go fmt` and `go vet` from the Go 1.27 toolchain, and rebuild
your editor tools with Go 1.27.

## 11. `mo/result` adds testify to your module graph

**Problem:** `mo/result/pipe.go` imports `testing` and
`github.com/stretchr/testify/assert` in a non-test file. When you import
`mo/result`, both packages are linked into your binary, and testify enters
your `go.sum`.

**Fix:** None needed. Be aware of it when you audit dependencies.
