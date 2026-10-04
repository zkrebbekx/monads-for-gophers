# Lesson 01: Option — "the value can be missing"

## The problem

A multi-tenant SaaS has many settings that can come from many levels. The
session timeout is an example:

1. The user can set an override.
2. The tenant admin can set an override.
3. The plan can set a default.
4. The platform has a global default.

Each level is a NULL-able database column. A bad value (0 minutes) must be
skipped.

The second problem: a request arrives on a custom domain, such as
`app.acme.com`. The login page needs the tenant's branding. Each step can
find nothing: an empty host, an unknown domain, a deleted tenant, a
suspended tenant.

## Before (`before.go`)

The "before" code uses `*int` for NULL-able values, and `(value, ok)` pairs
for lookups. It works. But:

- The compiler does not force a nil check before `*m`.
- Each lookup repeats `if !ok { return Branding{}, false }`.

## After (`after.go`)

- `mo.Option[int]` replaces `*int`. You cannot read the value without
  `Get`, `OrElse`, or `MustGet`, so you cannot forget the "missing" case.
- `FirstSome` coalesces the override chain.
- `Option.Map(positive)` drops a bad value. The method takes
  `func(T) (T, bool)`; return `false` to turn `Some` into `None`.
- `option.Pipe3` chains the domain lookup. Each `option.FlatMap` step runs
  only if the previous step found a value. The first `None` ends the chain.

## What you gain

- The "missing" case is in the TYPE, not in a comment.
- `mo.Option` implements `sql.Scanner` and `driver.Valuer`. A NULL column
  scans to `None` with no extra code.
- `mo.Option` implements `json.Marshaler`. `None` marshals as `null`.

## What it costs

- For a short override chain, the `before` loop is just as short. The
  gain is safety, not fewer lines.
- See gotchas 4 and 5 in [docs/gotchas.md](../../docs/gotchas.md): `omitzero`
  drops `Some(0)`, and JSON cannot tell `null` from a missing field.

## Exercise

Add a fifth level: a per-team override between the user and the tenant.
Count how many lines change in `before.go` and in `after.go`.
