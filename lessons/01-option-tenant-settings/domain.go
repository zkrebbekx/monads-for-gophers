// Package settings shows mo.Option on two everyday SaaS problems:
//
//  1. Resolve a setting through a chain of overrides
//     (user -> tenant -> plan -> global default).
//  2. Resolve a custom domain ("app.acme.com") to the branding of an
//     active tenant, where every step can find nothing.
//
// before.go solves both problems with pointers and "comma ok" checks.
// after.go solves the same problems with mo.Option.
package settings

import (
	"time"

	"github.com/samber/mo"
)

// DefaultSessionTimeout applies when no level in the chain sets a value.
const DefaultSessionTimeout = 30 * time.Minute

// DefaultBrandColor applies when a tenant has not uploaded a theme.
const DefaultBrandColor = "#4f46e5"

// Plan is a subscription plan. A plan can set a default session timeout.
type Plan struct {
	Name              string
	SessionTimeoutMin mo.Option[int]
}

// Tenant is a customer organisation.
//
// The mo.Option fields map to NULL-able database columns. mo.Option
// implements sql.Scanner and driver.Valuer, so a NULL column scans to None.
// It also implements json.Marshaler and IsZero, so `omitzero` drops a None
// field from the JSON output.
type Tenant struct {
	ID                string            `json:"id"`
	Suspended         bool              `json:"suspended"`
	Plan              Plan              `json:"-"`
	SessionTimeoutMin mo.Option[int]    `json:"session_timeout_min,omitzero"`
	BrandColor        mo.Option[string] `json:"brand_color,omitzero"`
}

// User is a member of a tenant. A user can override the session timeout.
type User struct {
	ID                string
	SessionTimeoutMin mo.Option[int]
}

// Branding is what the login page needs to render a white-label theme.
type Branding struct {
	TenantID string
	Color    string
}

// Directory is the read model that maps custom domains to tenants.
type Directory struct {
	DomainToTenant map[string]string
	Tenants        map[string]Tenant
}
