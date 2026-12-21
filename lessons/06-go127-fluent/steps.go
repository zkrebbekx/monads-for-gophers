package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The steps are plain Go functions with the (T, error) shape.
// Both pipelines use the same steps, so the only difference is the glue.

func parseHeader(h string) (sigHeader, error) {
	var out sigHeader
	for part := range strings.SplitSeq(h, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return sigHeader{}, ErrMalformedHeader
		}
		switch k {
		case "t":
			ts, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return sigHeader{}, fmt.Errorf("%w: %w", ErrMalformedHeader, err)
			}
			out.Timestamp = ts
		case "v1":
			out.SigHex = v
		}
	}
	if out.Timestamp == 0 || out.SigHex == "" {
		return sigHeader{}, ErrMalformedHeader
	}
	return out, nil
}

func fresh(now time.Time) func(sigHeader) (sigHeader, error) {
	return func(h sigHeader) (sigHeader, error) {
		if age := now.Sub(time.Unix(h.Timestamp, 0)); age > Tolerance || age < -Tolerance {
			return sigHeader{}, ErrExpired
		}
		return h, nil
	}
}

// Sign computes the v1 signature. The sender and the tests use it.
func Sign(secret []byte, ts int64, body []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	// A hash.Hash's Write never returns an error.
	_, _ = fmt.Fprintf(mac, "%d.", ts)
	_, _ = mac.Write(body)
	return mac.Sum(nil)
}

func matches(secret []byte, ts int64, body []byte) func([]byte) (signed, error) {
	return func(got []byte) (signed, error) {
		if !hmac.Equal(got, Sign(secret, ts, body)) {
			return nil, ErrBadSignature
		}
		return signed(body), nil
	}
}

func decodeEvent(b signed) (Event, error) {
	var e Event
	if err := json.Unmarshal(b, &e); err != nil {
		return Event{}, fmt.Errorf("decode event: %w", err)
	}
	return e, nil
}
