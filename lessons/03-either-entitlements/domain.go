// Package entitlements shows mo.Either on two SaaS problems:
//
//  1. Feature gating. "Can this tenant use SSO?" has two VALID answers:
//     a grant, or a paywall with an upgrade offer. A paywall is not an error.
//     It is a normal business outcome that carries data (which plan to sell).
//
//  2. Billing webhooks. The billing provider sends one of several event
//     types. mo.Either3 holds exactly one of three types, and the fold
//     function forces each handler to cover all three.
//
// The rule of thumb:
//
//   - Use Result[T] when the other track is a failure (an error).
//   - Use Either[L, R] when both tracks are valid outcomes with different data.
package entitlements

// Plan names, cheapest first.
const (
	PlanFree       = "free"
	PlanTeam       = "team"
	PlanEnterprise = "enterprise"
)

// planRank orders the plans, cheapest first.
func planRank() map[string]int { return map[string]int{PlanFree: 0, PlanTeam: 1, PlanEnterprise: 2} }

// Feature is a capability that a plan can unlock.
type Feature string

// The features the plans unlock.
const (
	FeatureSSO       Feature = "sso"
	FeatureAuditLog  Feature = "audit_log"
	FeatureAPIAccess Feature = "api_access"
)

// minPlan returns the cheapest plan that includes each feature.
func minPlan() map[Feature]string {
	return map[Feature]string{
		FeatureSSO:       PlanEnterprise,
		FeatureAuditLog:  PlanTeam,
		FeatureAPIAccess: PlanTeam,
	}
}

// seatLimit returns the number of seats that each plan includes.
func seatLimit() map[string]int {
	return map[string]int{PlanFree: 3, PlanTeam: 25, PlanEnterprise: 1000}
}

// Tenant is the subset of tenant data that entitlement checks need.
type Tenant struct {
	ID        string
	Plan      string
	SeatsUsed int
	// TrialFeatures are features that sales enabled for a time-boxed trial.
	TrialFeatures map[Feature]bool
}

// Grant is the "allowed" outcome. Reason feeds the audit trail.
type Grant struct {
	Feature Feature
	Reason  string
}

// Paywall is the "upgrade required" outcome. The UI uses it to render a
// call to action. It is data, not an error.
type Paywall struct {
	Feature     Feature
	CurrentPlan string
	UpgradeTo   string
	UpgradeURL  string
}

// Invite is a pending invitation to join a tenant.
type Invite struct {
	TenantID string
	Email    string
}

// SeatLimitReached is the "no seats left" outcome.
type SeatLimitReached struct {
	Limit      int
	UpgradeTo  string
	UpgradeURL string
}
