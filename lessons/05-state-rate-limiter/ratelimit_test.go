package ratelimit

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func t0() time.Time { return time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC) }

func at(ms int) time.Time { return t0().Add(time.Duration(ms) * time.Millisecond) }

func allowed(ds []Decision) []bool {
	out := make([]bool, len(ds))
	for i, d := range ds {
		out[i] = d.Allowed
	}
	return out
}

func TestReplay(t *testing.T) {
	Convey("Given the free-plan policy: burst 3, refill 1 token per second", t, func() {
		p := Policy{Capacity: 3, RefillPerSec: 1}
		full := Bucket{Tokens: 3, Last: t0()}

		Convey("When a client sends 5 requests in the same millisecond", func() {
			reqs := []Request{{at(0), 1}, {at(0), 1}, {at(0), 1}, {at(0), 1}, {at(0), 1}}
			got, end := Replay(p, full, reqs)

			Convey("Then the first 3 pass and the last 2 get HTTP 429", func() {
				So(allowed(got), ShouldResemble, []bool{true, true, true, false, false})
			})
			Convey("Then the 429 says to retry after 1 second", func() {
				So(got[3].RetryAfter, ShouldEqual, time.Second)
			})
			Convey("Then the end state is an empty bucket", func() {
				So(end.Tokens, ShouldEqual, 0)
			})
		})

		Convey("When the client slows down after the burst", func() {
			reqs := []Request{{at(0), 1}, {at(0), 1}, {at(0), 1}, {at(0), 1}, {at(1500), 1}, {at(1600), 1}}
			got, _ := Replay(p, full, reqs)

			Convey("Then the refill lets one more request through after 1.5s, but not two", func() {
				So(allowed(got), ShouldResemble, []bool{true, true, true, false, true, false})
			})
		})

		Convey("When an export endpoint costs 5 tokens", func() {
			got, _ := Replay(p, full, []Request{{at(0), 5}})

			Convey("Then it can never pass on this plan, and RetryAfter says so", func() {
				So(got[0].Allowed, ShouldBeFalse)
				So(got[0].RetryAfter, ShouldEqual, 2*time.Second)
			})
		})

		Convey("When the same traffic goes through the 'before' Limiter", func() {
			reqs := []Request{{at(0), 1}, {at(0), 1}, {at(0), 1}, {at(0), 1}, {at(1500), 1}, {at(1600), 1}, {at(9000), 2}}
			lim := &Limiter{Policy: p, Bucket: full}
			var before []Decision
			for _, r := range reqs {
				before = append(before, lim.Allow(r))
			}
			after, end := Replay(p, full, reqs)

			Convey("Then both versions give the same decisions and the same end state", func() {
				So(after, ShouldResemble, before)
				So(end, ShouldResemble, lim.Bucket)
			})
		})
	})

	Convey("Given one description of a request", t, func() {
		p := Policy{Capacity: 10, RefillPerSec: 1}
		step := p.Allow(Request{At: at(0), Cost: 4})

		Convey("When it runs against two different start states", func() {
			d1, _ := step.Run(Bucket{Tokens: 10, Last: t0()})
			d2, _ := step.Run(Bucket{Tokens: 2, Last: t0()})

			Convey("Then the same description gives different answers, and nothing is shared", func() {
				So(d1.Allowed, ShouldBeTrue)
				So(d2.Allowed, ShouldBeFalse)
			})
		})
	})
}
