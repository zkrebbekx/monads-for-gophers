package webhooks

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/monads-for-gophers/lessons/06-go127-fluent/fluent"
)

// Errors that this file's tests inject.
var (
	errX = errors.New("x")
)

// secret returns the signing secret of the tests.
func secret() []byte { return []byte("whsec_test") }

// body returns the webhook body the tests sign.
func body() []byte { return []byte(`{"id":"evt_1","type":"invoice.paid"}`) }

// now returns the fixed instant of the tests.
func now() time.Time { return time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC) }

func header(ts time.Time, sig []byte) string {
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), hex.EncodeToString(sig))
}

func TestVerify(t *testing.T) {
	good := header(now(), Sign(secret(), now().Unix(), body()))
	old := now().Add(-10 * time.Minute)

	cases := []struct {
		name    string
		header  string
		body    []byte
		wantErr error
	}{
		{"a valid signature", good, body(), nil},
		{"a header with no '=' in a part", "garbage", body(), ErrMalformedHeader},
		{"a header with a non-number timestamp", "t=abc,v1=00", body(), ErrMalformedHeader},
		{"a timestamp that is 10 minutes old", header(old, Sign(secret(), old.Unix(), body())), body(), ErrExpired},
		{"a body() that changed after signing", good, []byte(`{"id":"evt_1","type":"refund"}`), ErrBadSignature},
		{"a signature that is not hex", fmt.Sprintf("t=%d,v1=zz", now().Unix()), body(), hex.InvalidByteError('z')},
	}

	for _, c := range cases {
		Convey("Given a webhook with "+c.name, t, func() {
			Convey("When both pipelines verify it", func() {
				viaMo := VerifyMo(secret(), c.header, c.body, now())
				viaFluent := Verify(secret(), c.header, c.body, now())

				Convey("Then both give the same outcome", func() {
					So(viaFluent.Unwrap(), ShouldResemble, viaMo)
					if c.wantErr == nil {
						So(viaFluent.MustGet(), ShouldResemble, Event{ID: "evt_1", Type: "invoice.paid"})
					} else {
						So(errors.Is(viaFluent.Error(), c.wantErr), ShouldBeTrue)
					}
				})
			})
		})
	}
}

func TestFluentBasics(t *testing.T) {
	Convey("Given a fluent.Result that holds a string", t, func() {
		r := fluent.Ok("42")

		Convey("When it chains standard-library functions that change the type", func() {
			got := r.Then(strconv.Atoi).Map(func(n int) float64 { return float64(n) / 8 })

			Convey("Then each step's type flows into the next", func() {
				So(got.MustGet(), ShouldEqual, 5.25)
			})
		})

		Convey("When an early step fails", func() {
			calls := 0
			got := fluent.Ok("forty-two").
				Then(strconv.Atoi).
				Map(func(n int) int { calls++; return n * 2 })

			Convey("Then later steps do not run and the error is kept", func() {
				So(calls, ShouldEqual, 0)
				var numErr *strconv.NumError
				So(errors.As(got.Error(), &numErr), ShouldBeTrue)
			})
		})

		Convey("When it uses methods from the embedded mo.Result", func() {
			Convey("Then OrElse, IsOk, and the rest still work", func() {
				So(fluent.Err[int](errX).OrElse(7), ShouldEqual, 7)
				So(r.IsOk(), ShouldBeTrue)
			})
		})
	})

	Convey("Given a fluent.Option over a tenant lookup", t, func() {
		plans := map[string]string{"acme": "enterprise"}
		seats := map[string]int{"enterprise": 1000}

		Convey("When every lookup finds a value", func() {
			got := fluent.Some("acme").Lookup(lookupIn(plans)).Lookup(lookupIn(seats))

			Convey("Then the Option holds the seat limit", func() {
				So(got.Unwrap(), ShouldEqual, mo.Some(1000))
			})
		})

		Convey("When the first lookup finds nothing", func() {
			got := fluent.Some("globex").Lookup(lookupIn(plans)).Lookup(lookupIn(seats))

			Convey("Then the Option is None", func() {
				So(got.IsNone(), ShouldBeTrue)
			})
		})
	})

	Convey("Given two State steps on a counter", t, func() {
		incr := fluent.NewState(func(n int) (int, int) { return n, n + 1 })

		Convey("When they are chained with the Bind method", func() {
			both := incr.Bind(func(first int) fluent.State[int, string] {
				return fluent.NewState(func(n int) (string, int) {
					return fmt.Sprintf("first=%d second=%d", first, n), n + 1
				})
			})
			v, end := both.Run(10)

			Convey("Then the state threads through both steps", func() {
				So(v, ShouldEqual, "first=10 second=11")
				So(end, ShouldEqual, 12)
			})
		})
	})
}

func lookupIn[K comparable, V any](m map[K]V) func(K) (V, bool) {
	return func(k K) (V, bool) { v, ok := m[k]; return v, ok }
}
