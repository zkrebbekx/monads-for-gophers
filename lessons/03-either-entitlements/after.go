package entitlements

import (
	"fmt"
	"net/http"

	"github.com/samber/mo"
	"github.com/samber/mo/either"
)

func upgradeURL(tenantID, plan string) string {
	return fmt.Sprintf("https://billing.example.com/t/%s/upgrade?plan=%s", tenantID, plan)
}

// Check returns Either a Paywall (Left) or a Grant (Right).
// By convention, Right is the "right" (happy) path.
//
// The signature tells the full story. A reader does not need to know that
// a special error type exists.
//
// An unknown feature is a real bug, so a production version would return
// mo.Result[mo.Either[Paywall, Grant]]. This lesson treats an unknown
// feature as Enterprise-only to keep the focus on Either.
func Check(t Tenant, f Feature) mo.Either[Paywall, Grant] {
	if t.TrialFeatures[f] {
		return mo.Right[Paywall](Grant{Feature: f, Reason: "trial"})
	}
	need, known := minPlan()[f]
	if !known {
		need = PlanEnterprise
	}
	if planRank()[t.Plan] >= planRank()[need] {
		return mo.Right[Paywall](Grant{Feature: f, Reason: "plan " + t.Plan})
	}
	return mo.Left[Paywall, Grant](Paywall{
		Feature: f, CurrentPlan: t.Plan, UpgradeTo: need, UpgradeURL: upgradeURL(t.ID, need),
	})
}

// SSOPolicy says whether an invite must also pass the SSO entitlement.
type SSOPolicy int

const (
	// SSOOptional invites with the seat check only.
	SSOOptional SSOPolicy = iota
	// SSORequired also needs the SSO entitlement.
	SSORequired
)

// InviteMember chains two checks. Inviting a member needs the seat check,
// and inviting with SSO enforcement also needs the SSO entitlement.
//
// The two checks have different Left types (SeatLimitReached and Paywall),
// so the code first converts both to one Left type, Upsell, with
// either.MapLeft. Then either.FlatMapRight chains them: the second check
// runs only if the first check returned Right.
func InviteMember(t Tenant, email string, sso SSOPolicy) mo.Either[Upsell, Invite] {
	seat := either.MapLeft[SeatLimitReached, Invite](seatUpsell)(checkSeat(t, email))
	if sso != SSORequired {
		return seat
	}
	return either.FlatMapRight(func(inv Invite) mo.Either[Upsell, Invite] {
		sso := either.MapLeft[Paywall, Grant](paywallUpsell)(Check(t, FeatureSSO))
		return either.MapRight[Upsell](func(Grant) Invite { return inv })(sso)
	})(seat)
}

// Upsell is the one Left type that the UI knows how to render.
type Upsell struct {
	Message    string
	UpgradeURL string
}

func seatUpsell(s SeatLimitReached) Upsell {
	return Upsell{fmt.Sprintf("Your plan includes %d seats. Upgrade to %s for more.", s.Limit, s.UpgradeTo), s.UpgradeURL}
}

func paywallUpsell(p Paywall) Upsell {
	return Upsell{fmt.Sprintf("%s requires the %s plan.", p.Feature, p.UpgradeTo), p.UpgradeURL}
}

func checkSeat(t Tenant, email string) mo.Either[SeatLimitReached, Invite] {
	limit := seatLimit()[t.Plan]
	if t.SeatsUsed < limit {
		return mo.Right[SeatLimitReached](Invite{TenantID: t.ID, Email: email})
	}
	next := PlanEnterprise
	if t.Plan == PlanFree {
		next = PlanTeam
	}
	return mo.Left[SeatLimitReached, Invite](SeatLimitReached{Limit: limit, UpgradeTo: next, UpgradeURL: upgradeURL(t.ID, next)})
}

// HTTPResponse is the JSON that the API returns.
type HTTPResponse struct {
	Status int
	Body   map[string]string
}

// InviteResponse folds both tracks into one HTTP response.
// HTTP 402 Payment Required exists for exactly this case.
func InviteResponse(e mo.Either[Upsell, Invite]) HTTPResponse {
	return mo.Fold(e,
		func(inv Invite) HTTPResponse {
			return HTTPResponse{http.StatusCreated, map[string]string{"invited": inv.Email}}
		},
		func(u Upsell) HTTPResponse {
			return HTTPResponse{http.StatusPaymentRequired, map[string]string{"message": u.Message, "upgrade_url": u.UpgradeURL}}
		},
	)
}
