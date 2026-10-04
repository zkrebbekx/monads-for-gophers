// Package laws checks that mo.Option and mo.Result obey the three monad laws.
//
// You do not need the laws to USE a monad. They matter because they make
// refactoring safe. Each law is a promise that two pieces of code are the same:
//
//  1. Left identity:  Ok(a).FlatMap(f)  ==  f(a)
//     Wrapping a value and then chaining f is the same as calling f.
//
//  2. Right identity: m.FlatMap(Ok)  ==  m
//     Chaining "just wrap it again" changes nothing.
//
//  3. Associativity:  m.FlatMap(f).FlatMap(g)  ==  m.FlatMap(x => f(x).FlatMap(g))
//     You can split a long pipeline into named sub-pipelines, or inline
//     them again, and the behaviour does not change.
//
// Law 3 is the one you use every day: it is why you can extract three steps
// of a pipeline into a helper function without changing the outcome.
//
// The package has only tests (laws_test.go).
package laws
