package settings

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
)

func ptr(i int) *int { return &i }

func TestSessionTimeout(t *testing.T) {
	Convey("Given a user, a tenant, and a plan", t, func() {
		plan := Plan{Name: "pro", SessionTimeoutMin: mo.Some(120)}

		Convey("When only the plan sets a timeout", func() {
			got := SessionTimeout(User{}, Tenant{Plan: plan})
			before := SessionTimeoutBefore(LegacyOverrides{PlanMin: ptr(120)})

			Convey("Then the plan value applies, and both versions agree", func() {
				So(got, ShouldEqual, 120*time.Minute)
				So(before, ShouldEqual, got)
			})
		})

		Convey("When the user sets a bad override of 0", func() {
			u := User{SessionTimeoutMin: mo.Some(0)}
			tn := Tenant{SessionTimeoutMin: mo.Some(15), Plan: plan}
			got := SessionTimeout(u, tn)
			before := SessionTimeoutBefore(LegacyOverrides{UserMin: ptr(0), TenantMin: ptr(15), PlanMin: ptr(120)})

			Convey("Then the chain skips it and the tenant value applies", func() {
				So(got, ShouldEqual, 15*time.Minute)
				So(before, ShouldEqual, got)
			})
		})

		Convey("When no level sets a timeout", func() {
			got := SessionTimeout(User{}, Tenant{})

			Convey("Then the global default applies", func() {
				So(got, ShouldEqual, DefaultSessionTimeout)
				So(SessionTimeoutBefore(LegacyOverrides{}), ShouldEqual, got)
			})
		})
	})
}

func TestBrandingForHost(t *testing.T) {
	Convey("Given a directory with one active and one suspended tenant", t, func() {
		d := Directory{
			DomainToTenant: map[string]string{
				"app.acme.com":     "acme",
				"portal.globex.io": "globex",
				"old.initech.com":  "initech",
			},
			Tenants: map[string]Tenant{
				"acme":    {ID: "acme", BrandColor: mo.Some("#ff0000")},
				"globex":  {ID: "globex"},
				"initech": {ID: "initech", Suspended: true},
			},
		}

		cases := []struct {
			name string
			host string
			want mo.Option[Branding]
		}{
			{"a known host with a port and upper case", " APP.acme.com:443 ", mo.Some(Branding{"acme", "#ff0000"})},
			{"a known host without a theme", "portal.globex.io", mo.Some(Branding{"globex", DefaultBrandColor})},
			{"a host of a suspended tenant", "old.initech.com", mo.None[Branding]()},
			{"an unknown host", "evil.example", mo.None[Branding]()},
			{"an empty host", "   ", mo.None[Branding]()},
		}

		for _, c := range cases {
			Convey("When the request comes from "+c.name, func() {
				got := d.BrandingForHost(c.host)
				b, ok := d.BrandingForHostBefore(c.host)

				Convey("Then the Option pipeline gives the expected branding", func() {
					So(got, ShouldEqual, c.want)
				})
				Convey("And the 'before' version gives the same answer", func() {
					So(mo.TupleToOption(b, ok), ShouldEqual, got)
				})
			})
		}
	})
}

func TestOptionAtTheEdges(t *testing.T) {
	Convey("Given a tenant serialised to JSON with omitzero", t, func() {
		Convey("When the brand color is None", func() {
			out, err := json.Marshal(Tenant{ID: "acme"})

			Convey("Then the field is not in the output", func() {
				So(err, ShouldBeNil)
				So(string(out), ShouldEqual, `{"id":"acme","suspended":false}`)
			})
		})

		Convey("When the session timeout is Some(0)", func() {
			out, err := json.Marshal(Tenant{ID: "acme", SessionTimeoutMin: mo.Some(0)})

			Convey("Then omitzero ALSO drops it, because Option.IsZero is true for Some(zero value)", func() {
				So(err, ShouldBeNil)
				So(string(out), ShouldEqual, `{"id":"acme","suspended":false}`)
			})
		})
	})

	Convey("Given a NULL-able database column", t, func() {
		var col mo.Option[int]

		Convey("When the driver returns NULL", func() {
			err := col.Scan(nil)

			Convey("Then the option is None", func() {
				So(err, ShouldBeNil)
				So(col.IsNone(), ShouldBeTrue)
			})
		})

		Convey("When the driver returns an int64", func() {
			err := col.Scan(int64(45))

			Convey("Then the option is Some of the converted int", func() {
				So(err, ShouldBeNil)
				So(col, ShouldEqual, mo.Some(45))
			})
		})
	})
}
