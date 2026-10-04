// Package fluent adds type-changing methods to mo types with a Go 1.27
// feature: generic methods (methods with their own type parameters).
//
// # The problem
//
// mo supports Go 1.18. Before Go 1.27, a method could not declare its own
// type parameters. So mo.Result[T].Map must return mo.Result[T], the SAME T:
//
//	func (r Result[T]) Map(f func(T) (T, error)) Result[T]
//
// To change the type (Result[string] -> Result[int]), mo has free functions
// in sub-packages, and you compose them inside out with Pipe:
//
//	result.Pipe2(r, result.Map(parse), result.FlatMap(lookup))
//
// # The Go 1.27 fix
//
// A method can now have a type parameter:
//
//	func (r Result[T]) Then[U any](f func(T) (U, error)) Result[U]
//
// So a pipeline reads left to right, as a chain of method calls:
//
//	fluent.Ok(raw).Then(parse).Then(lookup)
//
// # Why a wrapper type?
//
// Go does not let you add methods to a type from another package. So this
// package defines its own types that EMBED the mo types. Embedding keeps
// every mo method (Get, MustGet, OrElse, IsOk, ...). Unwrap returns the
// plain mo value for code that expects it.
//
// # What Go 1.27 still cannot do
//
// An interface method cannot have type parameters. This does not compile:
//
//	type Monad[T any] interface {
//		FlatMap[U any](func(T) Monad[U]) Monad[U] // error: interface method must have no type parameters
//	}
//
// So Go still has no single "Monad" interface. Each type gets its own
// methods. That is fine in practice: you use concrete types.
package fluent

import "github.com/samber/mo"

// Result is mo.Result plus type-changing methods.
type Result[T any] struct{ mo.Result[T] }

// Ok wraps a value on the success track.
func Ok[T any](v T) Result[T] { return Result[T]{mo.Ok(v)} }

// Err puts an error on the failure track.
func Err[T any](err error) Result[T] { return Result[T]{mo.Err[T](err)} }

// Try adapts a Go (T, error) pair.
func Try[T any](v T, err error) Result[T] { return Result[T]{mo.TupleToResult(v, err)} }

// From wraps an existing mo.Result.
func From[T any](r mo.Result[T]) Result[T] { return Result[T]{r} }

// Unwrap returns the plain mo.Result.
func (r Result[T]) Unwrap() mo.Result[T] { return r.Result }

// Map applies f on the success track. f cannot fail.
// It shadows mo.Result.Map, which cannot change the type.
func (r Result[T]) Map[U any](f func(T) U) Result[U] {
	v, err := r.Get()
	if err != nil {
		return Err[U](err)
	}
	return Ok(f(v))
}

// Then applies f on the success track. f has the normal Go shape
// func(T) (U, error), so you can pass strconv.Atoi, hex.DecodeString,
// url.Parse, and your own functions without an adapter.
func (r Result[T]) Then[U any](f func(T) (U, error)) Result[U] {
	v, err := r.Get()
	if err != nil {
		return Err[U](err)
	}
	return Try(f(v))
}

// AndThen applies f on the success track, where f already returns a
// mo.Result. This is the monad "bind" (FlatMap) operation.
func (r Result[T]) AndThen[U any](f func(T) mo.Result[U]) Result[U] {
	v, err := r.Get()
	if err != nil {
		return Err[U](err)
	}
	return From(f(v))
}

// Option is mo.Option plus type-changing methods.
type Option[T any] struct{ mo.Option[T] }

// Some wraps a present value.
func Some[T any](v T) Option[T] { return Option[T]{mo.Some(v)} }

// None returns an absent value.
func None[T any]() Option[T] { return Option[T]{mo.None[T]()} }

// FromOption wraps an existing mo.Option.
func FromOption[T any](o mo.Option[T]) Option[T] { return Option[T]{o} }

// Unwrap returns the plain mo.Option.
func (o Option[T]) Unwrap() mo.Option[T] { return o.Option }

// Map applies f when a value is present.
func (o Option[T]) Map[U any](f func(T) U) Option[U] {
	if v, ok := o.Get(); ok {
		return Some(f(v))
	}
	return None[U]()
}

// Lookup applies a "comma ok" function, such as a map lookup.
func (o Option[T]) Lookup[U any](f func(T) (U, bool)) Option[U] {
	if v, ok := o.Get(); ok {
		return Option[U]{mo.TupleToOption(f(v))}
	}
	return None[U]()
}

// State is mo.State plus a Bind method.
type State[S, A any] struct{ mo.State[S, A] }

// NewState wraps a state function.
func NewState[S, A any](f func(S) (A, S)) State[S, A] { return State[S, A]{mo.NewState(f)} }

// Bind runs s, passes its value to f, and runs the result with the new state.
// Lesson 05 has to write this as a free function; here it is a method.
func (s State[S, A]) Bind[B any](f func(A) State[S, B]) State[S, B] {
	return NewState(func(st S) (B, S) {
		a, next := s.Run(st)
		return f(a).Run(next)
	})
}
