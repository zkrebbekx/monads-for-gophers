package signup

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
)

// flow is one of the three implementations, adapted to one shape.
type flow struct {
	name string
	run  func(Service, Request) mo.Result[Account]
}

// flows() returns the three signup implementations under test.
func flows() []flow {
	return []flow{
		{"before (if err != nil)", func(s Service, r Request) mo.Result[Account] {
			return mo.TupleToResult(s.SignupBefore(context.Background(), r))
		}},
		{"after (result.Pipe)", func(s Service, r Request) mo.Result[Account] {
			return s.Signup(context.Background(), r)
		}},
		{"after (mo.Do)", func(s Service, r Request) mo.Result[Account] {
			return s.SignupDo(context.Background(), r)
		}},
	}
}

// good() returns a valid signup request.
func good() Request {
	return Request{Email: " Ada@Example.com ", Password: "correct-horse-battery", Company: "Analytical Engines"}
}

func TestSignup(t *testing.T) {
	for _, f := range flows() {
		Convey("Given the "+f.name+" signup flow", t, func() {
			accounts := newFakeAccounts("taken@example.com")
			svc := Service{Accounts: accounts, Hash: fakeHash, Now: fixedNow}

			Convey("When a valid request arrives", func() {
				res := f.run(svc, good())

				Convey("Then the account is created with a normalised email and a hash", func() {
					acct, err := res.Get()
					So(err, ShouldBeNil)
					So(acct.Email, ShouldEqual, "ada@example.com")
					So(acct.PasswordHash, ShouldEqual, "hashed:21")
					So(ToResponse(res).Status, ShouldEqual, http.StatusCreated)
				})
			})

			Convey("When every field is bad", func() {
				res := f.run(svc, Request{Email: "nope", Password: "short"})

				Convey("Then ALL validation errors are reported together as a 422", func() {
					err := res.Error()
					So(errors.Is(err, ErrInvalidEmail), ShouldBeTrue)
					So(errors.Is(err, ErrWeakPassword), ShouldBeTrue)
					So(errors.Is(err, ErrMissingCompany), ShouldBeTrue)
					So(ToResponse(res).Status, ShouldEqual, http.StatusUnprocessableEntity)
				})
			})

			Convey("When the email belongs to a disposable domain", func() {
				req := good()
				req.Email = "x@mailinator.com"
				res := f.run(svc, req)

				Convey("Then the flow stops at validation", func() {
					So(errors.Is(res.Error(), ErrDisposable), ShouldBeTrue)
				})
			})

			Convey("When the email is already taken", func() {
				req := good()
				req.Email = "taken@example.com"
				res := f.run(svc, req)

				Convey("Then the result is ErrEmailTaken and a 409", func() {
					So(errors.Is(res.Error(), ErrEmailTaken), ShouldBeTrue)
					So(ToResponse(res).Status, ShouldEqual, http.StatusConflict)
				})
			})

			Convey("When the database fails during the insert", func() {
				accounts.failInsert = true
				res := f.run(svc, good())

				Convey("Then the error keeps its context and its cause, and maps to a 500", func() {
					So(res.Error().Error(), ShouldEqual, "insert account: connection refused")
					So(errors.Is(res.Error(), errDBDown), ShouldBeTrue)
					So(ToResponse(res).Status, ShouldEqual, http.StatusInternalServerError)
				})
			})

			Convey("When the database fails during the email check", func() {
				accounts.failCheck = true
				hashed := false
				svc.Hash = func(p string) (string, error) { hashed = true; return fakeHash(p) }
				res := f.run(svc, good())

				Convey("Then the later steps never run", func() {
					So(errors.Is(res.Error(), errDBDown), ShouldBeTrue)
					So(hashed, ShouldBeFalse)
				})
			})
		})
	}
}

func TestSignupDoSharpEdge(t *testing.T) {
	Convey("Given a signup service with a programming bug (a nil Accounts store)", t, func() {
		svc := Service{Accounts: nil, Hash: fakeHash, Now: fixedNow}

		Convey("When the mo.Do version runs", func() {
			res := svc.SignupDo(context.Background(), good())

			Convey("Then the nil-pointer panic does NOT crash; mo.Do turns it into an ordinary Err", func() {
				So(res.IsError(), ShouldBeTrue)
				So(res.Error().Error(), ShouldContainSubstring, "nil pointer dereference")
			})
		})

		Convey("When the result.Pipe version runs", func() {
			Convey("Then the bug panics loudly, as a bug should", func() {
				So(func() { svc.Signup(context.Background(), good()) }, ShouldPanic)
			})
		})
	})
}
