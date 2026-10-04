# Concepts

This page explains the vocabulary, with Go types. Read it after the README
and before lesson 01. Come back to it after each lesson.

## 1. The box

Each monad is a generic type that wraps a value:

| Type | Read it as |
|------|-----------|
| `mo.Option[T]` | "a `T`, or nothing" |
| `mo.Result[T]` | "a `T`, or an `error`" |
| `mo.Either[L, R]` | "an `L`, or an `R`" (both are valid) |
| `*mo.Future[T]` | "a `T` (or an `error`) that arrives later" |
| `mo.Task[T]` | "a recipe that makes a `Future[T]` each time you run it" |
| `mo.State[S, A]` | "a step that reads a state `S`, and returns an `A` and a new `S`" |

## 2. Putting a value in the box

Each monad has a way to wrap a plain value with no context. In the theory,
this operation is "return" or "pure".

| Monad | Wrap a value | Wrap the "other" case |
|-------|-------------|----------------------|
| Option | `mo.Some(v)` | `mo.None[T]()` |
| Result | `mo.Ok(v)` | `mo.Err[T](err)` |
| Either | `mo.Right[L](r)` | `mo.Left[L, R](l)` |

`mo` also has adapters from the shapes that Go code already uses:

| Go shape | Adapter |
|----------|---------|
| `v, ok := m[k]` | `mo.TupleToOption(v, ok)` |
| `p *T` | `mo.PointerToOption(p)` |
| `""`, `0`, `nil` mean "missing" | `mo.EmptyableToOption(v)` |
| `v, err := f()` | `mo.TupleToResult(v, err)` |

## 3. Map: change the value, keep the box

`Map` applies a plain function `T -> U` to the value inside the box. The
context does not change. A `None` stays `None`. An `Err` stays `Err`.

```
Map(f):   Result[T]  --(f: T -> U)-->  Result[U]
```

A type with `Map` is a **functor**.

## 4. FlatMap: chain a step that has its own box

Most real steps can fail too. Their shape is `T -> Result[U]`, not `T -> U`.
If you `Map` such a step, you get a box in a box:

```
Map(step):      Result[T]  -->  Result[Result[U]]   (wrong: nested)
FlatMap(step):  Result[T]  -->  Result[U]           (right: flattened)
```

`FlatMap` runs the step only when the box holds a value, and then flattens
the two boxes into one. A type with `FlatMap` (and a "wrap" function) is a
**monad**. The test `TestFunctorVsMonad` in [laws](../laws/laws_test.go)
shows the nesting.

## 5. The railway picture

Think of `Result` as two parallel tracks:

```
         validate      checkEmail      hash         insert
Ok  ───────●──────────────●─────────────●─────────────●──────▶ Account
            \              \
Err ─────────●──────────────●───────────────────────────────▶ error
```

Each `FlatMap` is a switch. A step can move the value from the Ok track to
the Err track. Nothing moves it back, unless you ask (`MapErr`, `Catch`,
`OrElse`). At the end, you collapse the two tracks into one value, with
`mo.Fold`, `Get`, or `OrElse`.

## 6. Names in other languages

| Idea | Haskell | Rust | mo (methods) | mo (free functions) |
|------|---------|------|--------------|---------------------|
| wrap | `return` / `pure` | `Some`, `Ok` | `mo.Some`, `mo.Ok` | — |
| map | `fmap` / `<$>` | `.map` | `.MapValue` (same type only) | `option.Map`, `result.Map` |
| bind | `>>=` | `.and_then` | `.FlatMap` (same type only) | `option.FlatMap`, `result.FlatMap` |
| early return | `do` notation | `?` operator | `mo.Do` + `.MustGet()` | — |
| collapse | `either` / `maybe` | `match` | `.OrElse`, `.Get` | `mo.Fold` |

The "same type only" note is the reason for lesson 06.

## 7. The laws

A monad must obey three laws. The [laws](../laws) package states them and
tests them. In short: you can always extract part of a pipeline into a
function, or inline it again, and the behaviour stays the same.
