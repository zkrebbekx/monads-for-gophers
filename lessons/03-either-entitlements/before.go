package entitlements

import "errors"

// ErrPaywall is the "before" way to say "upgrade required": an error.
// The caller must use errors.As to get the plan to sell, and must remember
// that this error is not a 500. Any middleware that logs every error as a
// failure now pages the on-call engineer for a normal sales event.
type ErrPaywall struct{ Paywall Paywall }

func (e *ErrPaywall) Error() string { return "upgrade required: " + string(e.Paywall.Feature) }

// CheckBefore returns (Grant, error) and hides the paywall inside the error.
func CheckBefore(t Tenant, f Feature) (Grant, error) {
	if t.TrialFeatures[f] {
		return Grant{Feature: f, Reason: "trial"}, nil
	}
	need, known := minPlan[f]
	if !known {
		return Grant{}, errors.New("unknown feature " + string(f))
	}
	if planRank[t.Plan] >= planRank[need] {
		return Grant{Feature: f, Reason: "plan " + t.Plan}, nil
	}
	return Grant{}, &ErrPaywall{Paywall{
		Feature: f, CurrentPlan: t.Plan, UpgradeTo: need, UpgradeURL: upgradeURL(t.ID, need),
	}}
}
