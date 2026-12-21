package entitlements

import (
	"errors"
	"fmt"
)

// ErrUnknownFeature is the error for a feature that no plan lists.
var ErrUnknownFeature = errors.New("unknown feature")

// PaywallError is the "before" way to say "upgrade required": an error.
// The caller must use errors.As to get the plan to sell, and must remember
// that this error is not a 500. Any middleware that logs every error as a
// failure now pages the on-call engineer for a normal sales event.
type PaywallError struct{ Paywall Paywall }

func (e *PaywallError) Error() string { return "upgrade required: " + string(e.Paywall.Feature) }

// CheckBefore returns (Grant, error) and hides the paywall inside the error.
func CheckBefore(t Tenant, f Feature) (Grant, error) {
	if t.TrialFeatures[f] {
		return Grant{Feature: f, Reason: "trial"}, nil
	}
	need, known := minPlan()[f]
	if !known {
		return Grant{}, fmt.Errorf("%w %s", ErrUnknownFeature, f)
	}
	if rank := planRank(); rank[t.Plan] >= rank[need] {
		return Grant{Feature: f, Reason: "plan " + t.Plan}, nil
	}
	return Grant{}, &PaywallError{Paywall{
		Feature: f, CurrentPlan: t.Plan, UpgradeTo: need, UpgradeURL: upgradeURL(t.ID, need),
	}}
}
