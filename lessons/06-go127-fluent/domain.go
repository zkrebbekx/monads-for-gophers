// Package webhooks verifies a signed inbound webhook, in the style that
// Stripe, GitHub, and Slack use. The sender puts a header like:
//
//	Webhook-Signature: t=1791115200,v1=5257a869e7ec... (hex HMAC-SHA256)
//
// To accept the request, the receiver must:
//
//  1. Parse the header into a timestamp and a hex signature.
//  2. Reject an old timestamp (this stops replay attacks).
//  3. Decode the hex signature.
//  4. Compare it with HMAC-SHA256(secret, "<t>.<body>") in constant time.
//  5. Decode the JSON body into an event.
//
// Every step changes the type of the value, and every step can fail. That
// is the worst case for mo before Go 1.27. The two files show the
// difference:
//
//   - verify_mo.go:     plain mo, with result.Pipe and free functions.
//   - verify_fluent.go: the fluent wrapper, with Go 1.27 generic methods.
package webhooks

import (
	"errors"
	"time"
)

// Tolerance is the maximum age of a signed request.
const Tolerance = 5 * time.Minute

// The errors Verify returns.
var (
	ErrMalformedHeader = errors.New("malformed signature header")
	ErrExpired         = errors.New("signature timestamp is too old")
	ErrBadSignature    = errors.New("signature does not match")
)

// Event is the decoded webhook body.
type Event struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// sigHeader is the parsed header.
type sigHeader struct {
	Timestamp int64
	SigHex    string
}

// signed is a body that passed verification.
type signed []byte
