package entitlements

import (
	"encoding/json"
	"fmt"

	"github.com/samber/mo"
)

// The three billing events that the platform handles.
type (
	// InvoicePaid is a paid invoice.
	InvoicePaid struct {
		TenantID    string `json:"tenant_id"`
		AmountCents int64  `json:"amount_cents"`
	}
	// PaymentFailed is a failed charge attempt.
	PaymentFailed struct {
		TenantID string `json:"tenant_id"`
		Attempt  int    `json:"attempt"`
	}
	// SubscriptionCanceled is a canceled subscription.
	SubscriptionCanceled struct {
		TenantID string `json:"tenant_id"`
	}
)

// BillingEvent holds exactly one of the three event types.
type BillingEvent = mo.Either3[InvoicePaid, PaymentFailed, SubscriptionCanceled]

// DecodeBillingEvent turns raw JSON into a typed event.
//
// Two contexts nest here, and each has one job:
//   - Result: "did decoding work?" (bad JSON, unknown type -> Err)
//   - Either3: "which of the three events is it?"
func DecodeBillingEvent(raw []byte) mo.Result[BillingEvent] {
	var envelope struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return mo.Errf[BillingEvent]("decode envelope: %w", err)
	}

	switch envelope.Type {
	case "invoice.paid":
		return decodeAs(envelope.Data, mo.NewEither3Arg1[InvoicePaid, PaymentFailed, SubscriptionCanceled])
	case "invoice.payment_failed":
		return decodeAs(envelope.Data, mo.NewEither3Arg2[InvoicePaid, PaymentFailed, SubscriptionCanceled])
	case "customer.subscription.deleted":
		return decodeAs(envelope.Data, mo.NewEither3Arg3[InvoicePaid, PaymentFailed, SubscriptionCanceled])
	default:
		return mo.Errf[BillingEvent]("unknown billing event type %q", envelope.Type)
	}
}

func decodeAs[T any](data json.RawMessage, wrap func(T) BillingEvent) mo.Result[BillingEvent] {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return mo.Errf[BillingEvent]("decode %T: %w", v, err)
	}
	return mo.Ok(wrap(v))
}

// Fold3 calls the one function that matches the value in e.
//
// mo.Either3 has Match, but Match must return another Either3. Fold3
// returns any type R, which is what a handler needs.
//
// This is the important property: a caller MUST pass three functions. If
// the platform adds a fourth event type, BillingEvent becomes an Either4,
// and every Fold3 call stops compiling. A "switch event.Type" has no such
// check, so a new event type falls into "default" without a sound.
func Fold3[A, B, C, R any](e mo.Either3[A, B, C], onA func(A) R, onB func(B) R, onC func(C) R) R {
	if a, ok := e.Arg1(); ok {
		return onA(a)
	}
	if b, ok := e.Arg2(); ok {
		return onB(b)
	}
	c, _ := e.Arg3()
	return onC(c)
}

// Action is what the webhook handler decides to do.
type Action struct {
	TenantID string
	Do       string
}

// HandleBillingWebhook is the full handler: decode, then route.
func HandleBillingWebhook(raw []byte) mo.Result[Action] {
	ev, err := DecodeBillingEvent(raw).Get()
	if err != nil {
		return mo.Err[Action](err)
	}
	return mo.Ok(Fold3(ev,
		func(p InvoicePaid) Action {
			return Action{p.TenantID, fmt.Sprintf("record payment of %d cents; clear dunning flag", p.AmountCents)}
		},
		func(f PaymentFailed) Action {
			if f.Attempt >= 3 {
				return Action{f.TenantID, "downgrade to free plan"}
			}
			return Action{f.TenantID, fmt.Sprintf("send dunning email #%d", f.Attempt)}
		},
		func(c SubscriptionCanceled) Action {
			return Action{c.TenantID, "schedule data export and end of access"}
		},
	))
}
