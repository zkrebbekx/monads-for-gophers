package entitlements

import (
	"errors"
	"net/http"
	"testing"

	"github.com/samber/mo"
	. "github.com/smartystreets/goconvey/convey"
)

func TestCheck(t *testing.T) {
	Convey("Given a tenant on the team plan", t, func() {
		tn := Tenant{ID: "acme", Plan: PlanTeam}

		Convey("When it asks for the audit log, which the team plan includes", func() {
			got := Check(tn, FeatureAuditLog)

			Convey("Then the answer is Right(Grant)", func() {
				So(got, ShouldResemble, mo.Right[Paywall](Grant{FeatureAuditLog, "plan team"}))
			})
		})

		Convey("When it asks for SSO, which needs Enterprise", func() {
			got := Check(tn, FeatureSSO)

			Convey("Then the answer is Left(Paywall) with the plan to sell", func() {
				p, isPaywall := got.Left()
				So(isPaywall, ShouldBeTrue)
				So(p.UpgradeTo, ShouldEqual, PlanEnterprise)
				So(p.UpgradeURL, ShouldEqual, "https://billing.example.com/t/acme/upgrade?plan=enterprise")
			})

			Convey("Then the 'before' version hides the same data inside an error", func() {
				_, err := CheckBefore(tn, FeatureSSO)
				var pw *PaywallError
				So(errors.As(err, &pw), ShouldBeTrue)
				So(pw.Paywall, ShouldResemble, got.MustLeft())
			})
		})

		Convey("When sales enabled an SSO trial", func() {
			tn.TrialFeatures = map[Feature]bool{FeatureSSO: true}
			got := Check(tn, FeatureSSO)

			Convey("Then the answer is Right(Grant) with the reason 'trial'", func() {
				So(got.MustRight().Reason, ShouldEqual, "trial")
			})
		})
	})
}

func TestInviteMember(t *testing.T) {
	Convey("Given the invite flow", t, func() {
		Convey("When a free tenant with free seats invites without SSO", func() {
			res := InviteResponse(InviteMember(Tenant{ID: "a", Plan: PlanFree, SeatsUsed: 1}, "x@a.com", SSOOptional))

			Convey("Then the API returns 201", func() {
				So(res.Status, ShouldEqual, http.StatusCreated)
			})
		})

		Convey("When a free tenant has used all three seats", func() {
			res := InviteResponse(InviteMember(Tenant{ID: "a", Plan: PlanFree, SeatsUsed: 3}, "x@a.com", SSORequired))

			Convey("Then the API returns 402 with a seat upsell, and the SSO check never runs", func() {
				So(res.Status, ShouldEqual, http.StatusPaymentRequired)
				So(res.Body["message"], ShouldEqual, "Your plan includes 3 seats. Upgrade to team for more.")
			})
		})

		Convey("When a team tenant with free seats invites with SSO enforcement", func() {
			res := InviteResponse(InviteMember(Tenant{ID: "a", Plan: PlanTeam, SeatsUsed: 4}, "x@a.com", SSORequired))

			Convey("Then the seat check passes and the SSO check returns the upsell", func() {
				So(res.Status, ShouldEqual, http.StatusPaymentRequired)
				So(res.Body["message"], ShouldEqual, "sso requires the enterprise plan.")
			})
		})

		Convey("When an enterprise tenant invites with SSO enforcement", func() {
			e := InviteMember(Tenant{ID: "a", Plan: PlanEnterprise}, "x@a.com", SSORequired)

			Convey("Then the invite goes through", func() {
				So(e.MustRight(), ShouldResemble, Invite{TenantID: "a", Email: "x@a.com"})
			})
		})
	})
}

func TestBillingWebhook(t *testing.T) {
	Convey("Given the billing webhook handler", t, func() {
		cases := []struct {
			name, body, want string
		}{
			{
				"invoice.paid", `{"type":"invoice.paid","data":{"tenant_id":"t1","amount_cents":4900}}`,
				"record payment of 4900 cents; clear dunning flag",
			},
			{
				"a first failed payment", `{"type":"invoice.payment_failed","data":{"tenant_id":"t1","attempt":1}}`,
				"send dunning email #1",
			},
			{
				"a third failed payment", `{"type":"invoice.payment_failed","data":{"tenant_id":"t1","attempt":3}}`,
				"downgrade to free plan",
			},
			{
				"a cancellation", `{"type":"customer.subscription.deleted","data":{"tenant_id":"t1"}}`,
				"schedule data export and end of access",
			},
		}
		for _, c := range cases {
			Convey("When it receives "+c.name, func() {
				got := HandleBillingWebhook([]byte(c.body))

				Convey("Then it picks the matching action", func() {
					So(got.MustGet(), ShouldResemble, Action{"t1", c.want})
				})
			})
		}

		Convey("When it receives an event type it does not know", func() {
			got := HandleBillingWebhook([]byte(`{"type":"charge.refunded","data":{}}`))

			Convey("Then the result is an Err, not a silent no-op", func() {
				So(got.Error(), ShouldBeError, `unknown billing event type "charge.refunded"`)
			})
		})

		Convey("When the body is not JSON", func() {
			got := HandleBillingWebhook([]byte(`<xml/>`))

			Convey("Then the result is an Err", func() {
				So(got.IsError(), ShouldBeTrue)
			})
		})
	})
}
