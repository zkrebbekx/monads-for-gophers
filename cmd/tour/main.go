// Command tour runs one scenario from each lesson and prints what happens.
//
//	go run ./cmd/tour
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samber/mo"

	settings "github.com/zkrebbekx/monads-for-gophers/lessons/01-option-tenant-settings"
	signup "github.com/zkrebbekx/monads-for-gophers/lessons/02-result-signup"
	entitlements "github.com/zkrebbekx/monads-for-gophers/lessons/03-either-entitlements"
	dashboard "github.com/zkrebbekx/monads-for-gophers/lessons/04-future-task-dashboard"
	ratelimit "github.com/zkrebbekx/monads-for-gophers/lessons/05-state-rate-limiter"
	webhooks "github.com/zkrebbekx/monads-for-gophers/lessons/06-go127-fluent"
)

// The tenants of the tour.
const (
	tenantAcme    = "acme"
	tenantInitech = "initech"
)

// errUnavailable is the billing provider's failure in the dashboard tour.
var errUnavailable = errors.New("503")

func section(title string) { fmt.Printf("\n== %s %s\n", title, strings.Repeat("=", 60-len(title))) }

func main() {
	ctx := context.Background()
	tourOption()
	tourResult(ctx)
	tourEither()
	tourTasks(ctx)
	tourState()
	tourWebhooks()
}

// tourOption resolves branding by custom domain.
func tourOption() {
	section("01 Option: white-label branding by custom domain")
	dir := settings.Directory{
		DomainToTenant: map[string]string{"app.acme.com": tenantAcme, "old.initech.com": tenantInitech},
		Tenants: map[string]settings.Tenant{
			tenantAcme:    {ID: tenantAcme, BrandColor: mo.Some("#ff0000")},
			tenantInitech: {ID: tenantInitech, Suspended: true},
		},
	}
	for _, host := range []string{"APP.acme.com:443", "old.initech.com", "unknown.example"} {
		fmt.Printf("%-18s -> %s\n", host, showOption(dir.BrandingForHost(host)))
	}
}

// tourResult runs the signup pipeline.
func tourResult(ctx context.Context) {
	section("02 Result: signup pipeline")
	svc := signup.Service{Accounts: newMemAccounts(), Hash: func(string) (string, error) { return "hash", nil }, Now: time.Now}
	for _, req := range []signup.Request{
		{Email: "ada@example.com", Password: "correct-horse-battery", Company: "Engines"},
		{Email: "ada@example.com", Password: "correct-horse-battery", Company: "Engines"},
		{Email: "nope", Password: "short"},
	} {
		r := signup.ToResponse(svc.Signup(ctx, req))
		fmt.Printf("%-16q -> %d %s\n", req.Email, r.Status, strings.ReplaceAll(r.Body, "\n", "; "))
	}
}

// tourEither answers a paywall instead of an error.
func tourEither() {
	section("03 Either: paywall instead of error")
	for _, tn := range []entitlements.Tenant{
		{ID: tenantAcme, Plan: entitlements.PlanTeam, SeatsUsed: 4},
		{ID: "tiny", Plan: entitlements.PlanFree, SeatsUsed: 3},
		{ID: "bigco", Plan: entitlements.PlanEnterprise},
	} {
		r := entitlements.InviteResponse(entitlements.InviteMember(tn, "new@x.com", entitlements.SSORequired))
		fmt.Printf("%-6s (%s) -> %d %v\n", tn.ID, tn.Plan, r.Status, r.Body)
	}
	action := entitlements.HandleBillingWebhook([]byte(`{"type":"invoice.payment_failed","data":{"tenant_id":"acme","attempt":3}}`))
	fmt.Printf("webhook payment_failed#3 -> %+v\n", action.MustGet())
}

// tourTasks fans out the dashboard and retries a payment.
func tourTasks(ctx context.Context) {
	section("04 Future + Task: dashboard fan-out and payment retry")
	slow := func(d time.Duration) { time.Sleep(d) }
	src := dashboard.Sources{
		Usage: func(context.Context, string) (dashboard.Usage, error) {
			slow(80 * time.Millisecond)
			return dashboard.Usage{APICalls: 1200}, nil
		},
		Billing: func(context.Context, string) (dashboard.Billing, error) {
			slow(80 * time.Millisecond)
			return dashboard.Billing{}, errUnavailable
		},
		CachedBilling: func(string) (dashboard.Billing, error) { return dashboard.Billing{MRRCents: 39900}, nil },
		Activity: func(context.Context, string) ([]string, error) {
			slow(80 * time.Millisecond)
			return []string{"ada invited bob"}, nil
		},
	}
	start := time.Now()
	view := dashboard.Load(ctx, src, tenantAcme)
	v := view.MustGet()
	fmt.Printf("3 calls x 80ms took %v -> usage=%+v billing=%+v\n", time.Since(start).Round(10*time.Millisecond), v.Usage, v.Billing)
	fmt.Printf("activity widget -> %s\n", showOption(view.MustGet().Activity))

	attempts := 0
	api := func(context.Context, dashboard.ChargeRequest) (string, error) {
		attempts++
		if attempts < 3 {
			return "", fmt.Errorf("%w: HTTP 503", dashboard.ErrTransient)
		}
		return "ch_123", nil
	}
	policy := dashboard.RetryPolicy{Attempts: 5, Backoff: dashboard.ExponentialBackoff(10 * time.Millisecond), Sleep: dashboard.SleepCtx}
	fmt.Printf("charge with retries -> %v after %d attempts\n", dashboard.Charge(ctx, api, tenantAcme, 4900, "inv_42", policy).MustGet(), attempts)
}

// tourState replays traffic through a rate limiter.
func tourState() {
	section("05 State: replay traffic through a rate limiter")
	t0 := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	var reqs []ratelimit.Request
	for _, ms := range []int{0, 0, 0, 0, 1500, 1600} {
		reqs = append(reqs, ratelimit.Request{At: t0.Add(time.Duration(ms) * time.Millisecond), Cost: 1})
	}
	decisions, end := ratelimit.Replay(ratelimit.Policy{Capacity: 3, RefillPerSec: 1}, ratelimit.Bucket{Tokens: 3, Last: t0}, reqs)
	for i, d := range decisions {
		status := 200
		if !d.Allowed {
			status = 429
		}
		fmt.Printf("req %d @%4dms -> %d (retry after %v)\n", i+1, reqs[i].At.Sub(t0).Milliseconds(), status, d.RetryAfter)
	}
	fmt.Printf("end state: %.1f tokens\n", end.Tokens)
}

// tourWebhooks verifies a signed webhook.
func tourWebhooks() {
	section("06 Go 1.27 generic methods: verify a signed webhook")
	secret, body := []byte("whsec_test"), []byte(`{"id":"evt_1","type":"invoice.paid"}`)
	now := time.Now()
	header := fmt.Sprintf("t=%d,v1=%x", now.Unix(), webhooks.Sign(secret, now.Unix(), body))
	fmt.Printf("valid   -> %s\n", showResult(webhooks.Verify(secret, header, body, now).Unwrap()))
	fmt.Printf("tamper  -> %s\n", showResult(webhooks.Verify(secret, header, []byte(`{"id":"evt_1","type":"refund"}`), now).Unwrap()))
	fmt.Printf("replay  -> %s\n", showResult(webhooks.Verify(secret, header, body, now.Add(time.Hour)).Unwrap()))
}

type memAccounts struct{ rows map[string]signup.Account }

func newMemAccounts() *memAccounts { return &memAccounts{rows: map[string]signup.Account{}} }

func (m *memAccounts) EmailTaken(_ context.Context, email string) (bool, error) {
	_, ok := m.rows[email]
	return ok, nil
}

func (m *memAccounts) Insert(_ context.Context, a signup.Account) (signup.Account, error) {
	a.ID = fmt.Sprintf("acct_%d", len(m.rows)+1)
	m.rows[a.Email] = a
	return a, nil
}

func showOption[T any](o mo.Option[T]) string {
	if v, ok := o.Get(); ok {
		return fmt.Sprintf("Some(%+v)", v)
	}
	return "None"
}

func showResult[T any](r mo.Result[T]) string {
	v, err := r.Get()
	if err != nil {
		return fmt.Sprintf("Err(%v)", err)
	}
	return fmt.Sprintf("Ok(%+v)", v)
}
