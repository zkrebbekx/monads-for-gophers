package laws

import (
	"errors"
	"strconv"
	"testing"

	"github.com/samber/mo"
	"github.com/samber/mo/option"
	"github.com/samber/mo/result"
	. "github.com/smartystreets/goconvey/convey"
)

// Two steps that change the type and can fail:
//   parse:  string -> Result[int]
//   half:   int    -> Result[float64]   (fails on odd numbers)

var errOdd = errors.New("odd")

func parse(s string) mo.Result[int] { return mo.TupleToResult(strconv.Atoi(s)) }

func half(n int) mo.Result[float64] {
	if n%2 != 0 {
		return mo.Err[float64](errOdd)
	}
	return mo.Ok(float64(n) / 2)
}

func TestResultLaws(t *testing.T) {
	inputs := []string{"10", "7", "x"}

	Convey("Given the Result monad", t, func() {
		for _, in := range inputs {
			Convey("When the input is "+strconv.Quote(in), func() {
				Convey("Then left identity holds: Ok(a) >>= f == f(a)", func() {
					So(result.FlatMap(parse)(mo.Ok(in)), ShouldResemble, parse(in))
				})

				m := parse(in)
				Convey("Then right identity holds: m >>= Ok == m", func() {
					So(result.FlatMap(mo.Ok[int])(m), ShouldResemble, m)
				})

				Convey("Then associativity holds: (m >>= parse) >>= half == m >>= (x => parse(x) >>= half)", func() {
					src := mo.Ok(in)
					left := result.FlatMap(half)(result.FlatMap(parse)(src))
					right := result.FlatMap(func(s string) mo.Result[float64] {
						return result.FlatMap(half)(parse(s))
					})(src)
					So(left, ShouldResemble, right)
				})
			})
		}
	})
}

// Two lookups over a tenant directory:
//   planOf:  tenantID -> Option[plan]
//   seatsOf: plan     -> Option[int]

// plans() maps a tenant to its plan.
func plans() map[string]string { return map[string]string{"acme": "enterprise", "globex": "legacy"} }

// seats() maps a plan to its seat count.
func seats() map[string]int { return map[string]int{"enterprise": 1000} }

func planOf(id string) mo.Option[string] { v, ok := plans()[id]; return mo.TupleToOption(v, ok) }
func seatsOf(p string) mo.Option[int]    { v, ok := seats()[p]; return mo.TupleToOption(v, ok) }

func TestOptionLaws(t *testing.T) {
	ids := []string{"acme", "globex", "nobody"}

	Convey("Given the Option monad", t, func() {
		for _, id := range ids {
			Convey("When the tenant is "+strconv.Quote(id), func() {
				Convey("Then left identity holds", func() {
					So(option.FlatMap(planOf)(mo.Some(id)), ShouldResemble, planOf(id))
				})

				m := planOf(id)
				Convey("Then right identity holds", func() {
					So(option.FlatMap(mo.Some[string])(m), ShouldResemble, m)
				})

				Convey("Then associativity holds", func() {
					src := mo.Some(id)
					left := option.FlatMap(seatsOf)(option.FlatMap(planOf)(src))
					right := option.FlatMap(func(s string) mo.Option[int] {
						return option.FlatMap(seatsOf)(planOf(s))
					})(src)
					So(left, ShouldResemble, right)
				})
			})
		}
	})
}

func TestFunctorVsMonad(t *testing.T) {
	Convey("Given a step that itself returns a Result", t, func() {
		Convey("When it is applied with Map instead of FlatMap", func() {
			nested := result.Map(half)(parse("10"))

			Convey("Then the boxes nest: Result[Result[float64]]", func() {
				inner := nested.MustGet()
				So(inner.MustGet(), ShouldEqual, 5.0)
			})
		})

		Convey("When it is applied with FlatMap", func() {
			flat := result.FlatMap(half)(parse("10"))

			Convey("Then FlatMap flattens the boxes: Result[float64]", func() {
				So(flat.MustGet(), ShouldEqual, 5.0)
			})
		})
	})
}
