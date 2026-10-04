package webhooks

import (
	"encoding/hex"
	"time"

	"github.com/samber/mo"
	"github.com/samber/mo/result"
)

// lift adapts a (U, error) function to the func(T) mo.Result[U] shape that
// result.FlatMap needs. Plain mo needs an adapter like this for every step.
func lift[T, U any](f func(T) (U, error)) func(T) mo.Result[U] {
	return func(v T) mo.Result[U] { return mo.TupleToResult(f(v)) }
}

// VerifyMo is the plain mo version.
//
// Problems with this shape:
//   - The steps live inside result.FlatMap(lift(...)) wrappers.
//   - The step after "fresh" needs the header (for the timestamp) AND the
//     decoded bytes. A pipeline passes only one value, so the code must
//     nest a second pipeline inside a closure.
//   - result.Pipe2, Pipe3, ... has a fixed arity. Add a step, change the
//     function name.
func VerifyMo(secret []byte, header string, body []byte, now time.Time) mo.Result[Event] {
	return result.Pipe3(
		mo.TupleToResult(parseHeader(header)),
		result.FlatMap(lift(fresh(now))),
		result.FlatMap(func(h sigHeader) mo.Result[signed] {
			return result.Pipe1(
				mo.TupleToResult(hex.DecodeString(h.SigHex)),
				result.FlatMap(lift(matches(secret, h.Timestamp, body))),
			)
		}),
		result.FlatMap(lift(decodeEvent)),
	)
}
