package webhooks

import (
	"encoding/hex"
	"time"

	"github.com/samber/mo"

	"github.com/zkrebbekx/monads-for-gophers/lessons/06-go127-fluent/fluent"
)

// Verify is the Go 1.27 version. Read it top to bottom. Each line is one
// step, and each step changes the type:
//
//	string -> sigHeader -> sigHeader -> signed -> Event
//
// Note that the steps go in WITHOUT an adapter: Then accepts the normal Go
// shape func(T) (U, error). hex.DecodeString from the standard library
// plugs straight in.
//
// The signature step still needs the header AND the decoded bytes, so it
// still uses a nested chain. But the nested chain is also left to right.
func Verify(secret []byte, header string, body []byte, now time.Time) fluent.Result[Event] {
	return fluent.Try(parseHeader(header)).
		Then(fresh(now)).
		AndThen(func(h sigHeader) mo.Result[signed] {
			return fluent.Ok(h.SigHex).
				Then(hex.DecodeString).
				Then(matches(secret, h.Timestamp, body)).
				Unwrap()
		}).
		Then(decodeEvent)
}
