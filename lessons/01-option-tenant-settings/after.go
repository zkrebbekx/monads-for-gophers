package settings

import (
	"strings"
	"time"

	"github.com/samber/mo"
	"github.com/samber/mo/option"
)

// FirstSome returns the first present option, or None.
// It is SQL COALESCE for options.
func FirstSome[T any](candidates ...mo.Option[T]) mo.Option[T] {
	for _, c := range candidates {
		if c.IsPresent() {
			return c
		}
	}
	return mo.None[T]()
}

// positive keeps a value only if it is greater than zero.
// mo.Option.Map takes func(T) (T, bool): return false to turn Some into None.
func positive(m int) (int, bool) { return m, m > 0 }

func minutes(m int) time.Duration { return time.Duration(m) * time.Minute }

// SessionTimeout resolves the timeout with mo.Option.
//
// Read it top to bottom:
//  1. Drop each bad override (Some(0) becomes None).
//  2. Take the first override that is left.
//  3. Convert int minutes to time.Duration. The type changes, so this
//     step uses the free function option.Map, not the method.
//  4. Fall back to the global default.
func SessionTimeout(u User, t Tenant) time.Duration {
	chosen := FirstSome(
		u.SessionTimeoutMin.Map(positive),
		t.SessionTimeoutMin.Map(positive),
		t.Plan.SessionTimeoutMin.Map(positive),
	)
	return option.Map(minutes)(chosen).OrElse(DefaultSessionTimeout)
}

// BrandingForHost resolves branding as one pipeline.
//
// Each step returns an Option. FlatMap runs the next step only when the
// previous step found a value. The first None ends the pipeline, so the
// "if !ok { return }" lines disappear.
//
//	string -> Option[string] -> Option[string] -> Option[Tenant] -> Option[Branding]
func (d Directory) BrandingForHost(rawHost string) mo.Option[Branding] {
	return option.Pipe3(
		normalizeHost(rawHost),
		option.FlatMap(d.tenantIDForDomain),
		option.FlatMap(d.activeTenant),
		option.Map(toBranding),
	)
}

func normalizeHost(raw string) mo.Option[string] {
	host := strings.ToLower(strings.TrimSpace(raw))
	if h, _, found := strings.Cut(host, ":"); found {
		host = h
	}
	return mo.EmptyableToOption(host) // "" becomes None
}

func (d Directory) tenantIDForDomain(host string) mo.Option[string] {
	id, ok := d.DomainToTenant[host]
	return mo.TupleToOption(id, ok) // the "comma ok" pair becomes an Option
}

func (d Directory) activeTenant(id string) mo.Option[Tenant] {
	t, ok := d.Tenants[id]
	if !ok || t.Suspended {
		return mo.None[Tenant]()
	}
	return mo.Some(t)
}

func toBranding(t Tenant) Branding {
	return Branding{TenantID: t.ID, Color: t.BrandColor.OrElse(DefaultBrandColor)}
}
