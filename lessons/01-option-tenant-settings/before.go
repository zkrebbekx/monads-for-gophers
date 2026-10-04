package settings

import (
	"strings"
	"time"
)

// LegacyOverrides is the "before" shape: a nil pointer means "not set".
// The compiler does not force a nil check before a dereference.
type LegacyOverrides struct {
	UserMin   *int
	TenantMin *int
	PlanMin   *int
}

// SessionTimeoutBefore resolves the timeout with pointers.
// A zero or negative value is a bad override, so the chain skips it.
func SessionTimeoutBefore(o LegacyOverrides) time.Duration {
	for _, m := range []*int{o.UserMin, o.TenantMin, o.PlanMin} {
		if m != nil && *m > 0 {
			return time.Duration(*m) * time.Minute
		}
	}
	return DefaultSessionTimeout
}

// BrandingForHostBefore resolves branding with "comma ok" checks.
// Each step repeats the same "if not found, return the zero value" shape.
func (d Directory) BrandingForHostBefore(rawHost string) (Branding, bool) {
	host := strings.ToLower(strings.TrimSpace(rawHost))
	if h, _, found := strings.Cut(host, ":"); found {
		host = h
	}
	if host == "" {
		return Branding{}, false
	}

	tenantID, ok := d.DomainToTenant[host]
	if !ok {
		return Branding{}, false
	}

	tenant, ok := d.Tenants[tenantID]
	if !ok || tenant.Suspended {
		return Branding{}, false
	}

	color := DefaultBrandColor
	if c, ok := tenant.BrandColor.Get(); ok {
		color = c
	}
	return Branding{TenantID: tenant.ID, Color: color}, true
}
