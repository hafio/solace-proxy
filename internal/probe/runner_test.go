package probe

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func (e *env) probeCount(node, kind, result string) float64 {
	return e.rec.Counter(model.CounterProbeTotal, "a", node, kind, result)
}

// TestR1HAAndDRModes: ha mode sends P1 only and dr mode P1 and P2a to every
// node; the fake's counters show no health-check, no SEMP v2 and no other
// body; the round result carries the right records.
func TestR1HAAndDRModes(t *testing.T) {
	for _, mode := range []model.Mode{model.ModeHA, model.ModeDR} {
		t.Run(string(mode), func(t *testing.T) {
			e := newEnv(t)
			n1, s1 := e.startNode("a", "a1")
			n2, s2 := e.startNode("a", "a2") // a one-node-like second node is asked like any node
			n2.Update(func(s *fakebroker.Script) { s.Redundancy = fakebroker.NewRedundancy("Backup") })
			vpnList := []fakebroker.VPN{fakebroker.NewVPN("vpn one", model.LocalStatusUp)}
			for _, n := range []*fakebroker.Node{n1, n2} {
				n.Update(func(s *fakebroker.Script) { s.VPNs = vpnList })
			}
			e.start(mode, []string{"vpn one"}, s1, s2)
			r := e.sink.next(t)
			if r.Number != 1 || r.Synthetic || len(r.Nodes) != 2 || !r.Tick.Equal(testkit.DefaultStart()) {
				t.Fatalf("round %+v", r)
			}
			for _, nr := range r.Nodes {
				if nr.P1.Result != model.ResultOK || nr.HasP2a != (mode == model.ModeDR) {
					t.Errorf("node %v: %+v", nr.Node, nr)
				}
				if mode == model.ModeDR && (nr.P2a.Result != model.ResultOK || len(nr.P2a.Entries) != 1) {
					t.Errorf("node %v P2a: %+v", nr.Node, nr.P2a)
				}
				if len(nr.Addresses.Host) != 0 {
					t.Logf("addresses %+v", nr.Addresses) // the DNS task may or may not have run yet
				}
			}
			for _, n := range []*fakebroker.Node{n1, n2} {
				c := n.Counts()
				wantVPN := 0
				if mode == model.ModeDR {
					wantVPN = 1
				}
				if c.Redundancy != 1 || c.MessageVPN != wantVPN || c.Other != 0 || c.NotFound != 0 || c.Total != 1+wantVPN {
					t.Errorf("counts %+v", c)
				}
				for _, rq := range n.Requests() {
					if rq.Body != bodyRedundancy && rq.Body != bodyMessageVPN {
						t.Errorf("another body: %q", rq.Body)
					}
					if rq.Path != "/SEMP" {
						t.Errorf("path %q", rq.Path)
					}
				}
			}
			if got := e.probeCount("a1", "redundancy", "ok"); got != 1 {
				t.Errorf("probe_total %v", got)
			}
			e.noViolations()
		})
	}
}

// TestR10SlowAnswersCountOneRoundLate: at the defaults (timeout == interval,
// H39) answers of 2.5 s give `pending` in the first slow round only and then
// count one round late, every round, with a request at every tick; the round
// closes at tick + interval - 1 s (2 s) and carries its tick (R2, R3, R10,
// SC21).
func TestR10SlowAnswersCountOneRoundLate(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 2500 * time.Millisecond })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	const rounds = 4
	for n := 1; n <= rounds; n++ {
		tick := t0.Add(time.Duration(n-1) * 3 * time.Second)
		// ticker, DNS timer, watchdog timer, request timeout, answer delay, round close
		e.settle(6)
		e.clock.Advance(2 * time.Second) // the round close, tick + 2 s
		r := e.sink.next(t)
		p1 := r.Nodes[0].P1
		if r.Number != uint64(n) || !r.Tick.Equal(tick) {
			t.Fatalf("round %d: number %d tick %v", n, r.Number, r.Tick)
		}
		if n == 1 {
			if p1.Result != model.ResultPending {
				t.Fatalf("round 1: %+v, want pending in the first slow round", p1)
			}
		} else {
			// the answer of the round before, which ended 0.5 s after that round's close
			end := tick.Add(-500 * time.Millisecond)
			if p1.Result != model.ResultOK || p1.Duration != 2500*time.Millisecond || !p1.End.Equal(end) {
				t.Fatalf("round %d: %+v, want the answer of the round before", n, p1)
			}
			// an answer used is at most 2 x interval - 1 s old at the close,
			// counted from the start of its request (R3)
			if age := tick.Add(2 * time.Second).Sub(p1.End.Add(-p1.Duration)); age > 5*time.Second {
				t.Errorf("round %d: age %v", n, age)
			}
		}
		if got := node.Counts().Redundancy; got != n {
			t.Errorf("requests %d after round %d, want one per tick", got, n)
		}
		e.settle(5)
		beats := e.runner.count()
		e.clock.Advance(500 * time.Millisecond) // tick + 2.5 s: the answer ends
		e.waitBeat(beats + 1)
		e.settle(3)
		e.clock.Advance(500 * time.Millisecond) // the next tick: the request has ended, so a new one starts
	}
	if p, ok := e.probeCount("a1", "redundancy", "pending"), e.probeCount("a1", "redundancy", "ok"); p != 1 || ok != rounds-1 {
		t.Errorf("probe_total pending %v ok %v, want 1 and %d", p, ok, rounds-1)
	}
	// The runner measures a request when it books it, which is after the beat
	// that waitBeat saw: the beat comes before the report is taken in. So wait
	// for the booking of the fourth request, then read again a moment later:
	// request 5 is in flight and the clock stands still, so a fifth
	// observation could only be a duplicate.
	until(t, "the observation of every ended request", func() bool {
		return len(e.durations("a1", model.ProbeRedundancy)) >= rounds
	})
	quiet()
	got := e.durations("a1", model.ProbeRedundancy)
	if len(got) != rounds {
		t.Fatalf("durations %v, want %d", got, rounds)
	}
	for _, d := range got {
		if d != 2.5 {
			t.Errorf("durations %v", got)
		}
	}
	e.noViolations()
}

// slowNameNode starts a fake broker that the prober knows by a host name the
// resolver blocks on, so a request to it times out at the step resolve. A
// reply that hangs would time out as well, but the fake broker's hang timer
// stays armed until the broker sees the client go, and the tests below wait
// on the fake clock's timer count before they advance. The returned function
// makes the name answer for every lookup started after it; the lookups under
// way stay blocked until their deadlines.
func (e *env) slowNameNode() (*fakebroker.Node, model.NodeSpec, func()) {
	e.t.Helper()
	const host = "slow-a1.example.internal"
	node, spec := e.startNode("a", "a1")
	spec.Host = host
	e.res.setBlock(host, true)
	return node, spec, func() {
		e.t.Helper()
		// the DNS task's lookup and the one of the first request
		until(e.t, "both lookups to block", func() bool { return e.res.callCount(host) == 2 })
		e.res.set(host, netip.MustParseAddr("127.0.0.1"))
	}
}

// TestR10TimeoutThenAnswerInTime: at the defaults one request that times out
// is one miss when the next one answers within 2 s: `pending`, then that
// answer; the timeout is not counted as a sample (R3, R10, SC21).
func TestR10TimeoutThenAnswerInTime(t *testing.T) {
	e := newEnv(t)
	node, spec, unblock := e.slowNameNode()
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 1500 * time.Millisecond })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	// ticker, watchdog timer, the DNS lookup deadline, the request deadline, round close
	e.settle(5)
	unblock()
	e.clock.Advance(2 * time.Second) // t = 2: the close of round 1
	if r := e.sink.next(t); r.Number != 1 || r.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1: %+v", r.Nodes[0].P1)
	}
	e.clock.Advance(time.Second) // t = 3: request 1 times out at the tick, where request 2 starts
	// ticker, DNS timer, watchdog timer, request deadline, answer delay, round close
	e.settle(6)
	e.clock.Advance(1500 * time.Millisecond) // t = 4.5: the answer of request 2, inside its round
	r2 := e.sink.next(t)
	p1 := r2.Nodes[0].P1
	if r2.Number != 2 || p1.Result != model.ResultOK || p1.Duration != 1500*time.Millisecond || !p1.End.Equal(t0.Add(4500*time.Millisecond)) {
		t.Fatalf("round 2: number %d %+v, want the round's own answer", r2.Number, p1)
	}
	if p, ok, to := e.probeCount("a1", "redundancy", "pending"), e.probeCount("a1", "redundancy", "ok"), e.probeCount("a1", "redundancy", "timeout"); p != 1 || ok != 1 || to != 0 {
		t.Errorf("probe_total pending %v ok %v timeout %v, want 1, 1 and 0", p, ok, to)
	}
	// the timed-out request is still a failed request: one WARN, at the step it reached
	until(t, "the WARN of the timed-out request", func() bool { return len(e.failLines("timeout")) == 1 })
	if line := e.failLines("timeout")[0]; !strings.Contains(line, "step=resolve") {
		t.Errorf("line %q", line)
	}
	if got := node.Counts().Redundancy; got != 1 {
		t.Errorf("requests at the broker %d, want the second request only", got)
	}
	e.noViolations()
}

// TestR10TimeoutThenSlowAnswer: at the defaults one request that times out is
// two misses when the next one answers in 2 to 3 s: `pending`, `timeout`,
// then that answer one round late (R3, R10, SC21).
func TestR10TimeoutThenSlowAnswer(t *testing.T) {
	e := newEnv(t)
	node, spec, unblock := e.slowNameNode()
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 2500 * time.Millisecond })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	// ticker, watchdog timer, the DNS lookup deadline, the request deadline, round close
	e.settle(5)
	unblock()
	e.clock.Advance(2 * time.Second) // t = 2: the close of round 1
	if r := e.sink.next(t); r.Number != 1 || r.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1: %+v", r.Nodes[0].P1)
	}
	e.clock.Advance(time.Second) // t = 3: request 1 times out at the tick, where request 2 starts
	// ticker, DNS timer, watchdog timer, request deadline, answer delay, round close
	e.settle(6)
	e.clock.Advance(2 * time.Second) // t = 5: the close of round 2, request 2 still runs
	r2 := e.sink.next(t)
	p1 := r2.Nodes[0].P1
	if r2.Number != 2 || p1.Result != model.ResultTimeout || p1.Duration != 3*time.Second || !p1.End.Equal(t0.Add(3*time.Second)) {
		t.Fatalf("round 2: number %d %+v, want the timeout of request 1, ended at its tick + 3 s", r2.Number, p1)
	}
	e.settle(5)
	beats := e.runner.count()
	e.clock.Advance(500 * time.Millisecond) // t = 5.5: the answer of request 2
	e.waitBeat(beats + 1)
	e.settle(3)
	e.clock.Advance(500 * time.Millisecond) // t = 6: request 3
	e.settle(6)
	e.clock.Advance(2 * time.Second) // t = 8: the close of round 3
	r3 := e.sink.next(t)
	p1 = r3.Nodes[0].P1
	if r3.Number != 3 || p1.Result != model.ResultOK || p1.Duration != 2500*time.Millisecond || !p1.End.Equal(t0.Add(5500*time.Millisecond)) {
		t.Fatalf("round 3: number %d %+v, want the answer of request 2, one round late", r3.Number, p1)
	}
	if got := node.Counts().Redundancy; got != 2 {
		t.Errorf("requests at the broker %d, want requests 2 and 3", got)
	}
	e.noViolations()
}

// TestR10EveryRequestTimesOut: at the defaults a node whose requests all time
// out reads `pending` once and then `timeout` every round, and it is asked at
// every tick: each request ends at the next tick, where a new one starts (R3,
// R10, SC22).
func TestR10EveryRequestTimesOut(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	const rounds = 4
	for n := 1; n <= rounds; n++ {
		tick := t0.Add(time.Duration(n-1) * 3 * time.Second)
		until(t, "the request of this tick at the broker", func() bool { return node.Counts().Redundancy == n })
		e.closeArmed(tick.Add(2 * time.Second))
		e.clock.Advance(2 * time.Second) // the round close, tick + 2 s
		r := e.sink.next(t)
		p1 := r.Nodes[0].P1
		if r.Number != uint64(n) || !r.Tick.Equal(tick) {
			t.Fatalf("round %d: number %d tick %v", n, r.Number, r.Tick)
		}
		switch {
		case n == 1:
			if p1.Result != model.ResultPending {
				t.Fatalf("round 1: %+v, want pending", p1)
			}
		case p1.Result != model.ResultTimeout || p1.Duration != 3*time.Second || !p1.End.Equal(tick):
			t.Fatalf("round %d: %+v, want the timeout of the request before, ended at this tick", n, p1)
		}
		if got := node.Counts().Redundancy; got != n {
			t.Fatalf("requests %d in round %d, want one per tick", got, n)
		}
		e.clock.Advance(time.Second) // the next tick, the limit of the request in flight
	}
	if p, to := e.probeCount("a1", "redundancy", "pending"), e.probeCount("a1", "redundancy", "timeout"); p != 1 || to != rounds-1 {
		t.Errorf("probe_total pending %v timeout %v, want 1 and %d", p, to, rounds-1)
	}
	// each timed-out request is logged and measured once, when the runner
	// books it, whoever saw its limit first: the runner at the tick or the
	// request's own timer
	until(t, "one WARN per timed-out request", func() bool { return len(e.failLines("timeout")) == rounds })
	// a second line or observation, from the goroutine of a request that the
	// runner ended, would arrive a moment later: wait, then read again
	quiet()
	if n := len(e.failLines("timeout")); n != rounds {
		t.Errorf("%d WARN lines a moment later, want %d", n, rounds)
	}
	got := e.durations("a1", model.ProbeRedundancy)
	if len(got) != rounds {
		t.Fatalf("durations %v, want %d", got, rounds)
	}
	for _, d := range got {
		if d != 3 {
			t.Errorf("durations %v", got)
		}
	}
	e.noViolations()
}

// TestR3TimeoutAboveIntervalAlternates: with semp.timeout set to its bound,
// 2 x interval - 1 s (5 s), a request still runs at the tick after its own
// and no new one starts there; it ends at the close of that round and counts
// in it. So a node that never answers reads `pending`, `timeout`, `pending`,
// `timeout` and is asked every second tick: the alternation of R10 is still
// there when it is configured (R2, R3, R10).
func TestR3TimeoutAboveIntervalAlternates(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	t0 := e.clock.Now()
	// R3: the largest timeout the bound allows; the default equals the interval
	e.startWith(func(p *model.ProbeSpec) { p.Semp.Timeout = 5 * time.Second }, spec)
	for n := 1; n <= 4; n += 2 {
		tick := t0.Add(time.Duration(n-1) * 3 * time.Second)
		requests := (n + 1) / 2
		until(t, "the request of this tick at the broker", func() bool { return node.Counts().Redundancy == requests })
		e.closeArmed(tick.Add(2 * time.Second))
		e.clock.Advance(2 * time.Second) // the close of the round that started the request
		if r := e.sink.next(t); r.Number != uint64(n) || r.Nodes[0].P1.Result != model.ResultPending {
			t.Fatalf("round %d: number %d %+v, want pending", n, r.Number, r.Nodes[0].P1)
		}
		e.clock.Advance(time.Second) // the next tick: the request still runs, its limit is 2 s away
		// ticker, DNS timer, watchdog timer, request timeout, the broker's hang, round close:
		// the round of this tick is open and waits for the request
		e.settle(6)
		e.clock.Advance(2 * time.Second) // that round's close and the request's limit fall together
		r := e.sink.next(t)
		p1 := r.Nodes[0].P1
		if r.Number != uint64(n+1) || p1.Result != model.ResultTimeout || p1.Duration != 5*time.Second || !p1.End.Equal(tick.Add(5*time.Second)) {
			t.Fatalf("round %d: number %d %+v, want the timeout, ended at the close", n+1, r.Number, p1)
		}
		if got := node.Counts().Redundancy; got != requests {
			t.Fatalf("requests %d after round %d, want one per two ticks", got, n+1)
		}
		// ticker, DNS timer, watchdog timer: the broker saw the client go
		e.settle(3)
		e.clock.Advance(time.Second) // the tick after: a new request starts
	}
	e.noViolations()
}

// TestR3FourSecondAnswers: answers of 4 s, slower than one round, alternate
// `pending` and the answer, never two `pending` in a row (R3, R10).
func TestR3FourSecondAnswers(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 4 * time.Second })
	// R10: an answer slower than one round needs a semp.timeout above the
	// interval, which the bound of R3 allows; at the default (3 s) it would
	// time out
	e.startWith(func(p *model.ProbeSpec) { p.Semp.Timeout = 5 * time.Second }, spec)
	e.settle(6)
	e.clock.Advance(2 * time.Second)
	if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1 %+v", r.Nodes[0].P1)
	}
	e.settle(5)
	beats := e.runner.count()
	e.clock.Advance(time.Second) // t = 3: round 2 finds the request in flight; no new one starts
	e.waitBeat(beats + 1)
	e.settle(6)
	e.clock.Advance(time.Second) // t = 4: the answer ends, the round closes at once
	r2 := e.sink.next(t)
	if r2.Number != 2 || r2.Nodes[0].P1.Result != model.ResultOK || r2.Nodes[0].P1.Duration != 4*time.Second {
		t.Fatalf("round 2 %+v", r2.Nodes[0].P1)
	}
	if node.Counts().Redundancy != 1 {
		t.Errorf("a request started while one was in flight: %+v", node.Counts())
	}
	e.settle(3)
	beats = e.runner.count()
	e.clock.Advance(2 * time.Second) // t = 6: round 3 starts a new request
	e.waitBeat(beats + 1)
	e.settle(6)
	e.clock.Advance(2 * time.Second) // t = 8: close, the request still runs
	if r := e.sink.next(t); r.Number != 3 || r.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 3 %+v", r.Nodes[0].P1)
	}
	e.noViolations()
}

// handRunner returns a runner on the default settings that the test drives
// by hand, with its one node.
func (e *env) handRunner(spec model.NodeSpec) (*runner, *nodeState) {
	e.t.Helper()
	return e.handRunnerWith(func(*model.ProbeSpec) {}, spec)
}

// handRunnerWith is handRunner on the defaults as mutate changed them.
func (e *env) handRunnerWith(mutate func(*model.ProbeSpec), spec model.NodeSpec) (*runner, *nodeState) {
	e.t.Helper()
	pr := e.probes()
	mutate(&pr)
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr})
	if err != nil {
		e.t.Fatal(err)
	}
	r := newRunner(e.p, cfg)
	e.t.Cleanup(r.ticker.Stop)
	return r, r.order[0]
}

// sameDurations reports whether got holds exactly the durations of want, in
// seconds and in order.
func sameDurations(got []float64, want ...float64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// TestR3RequestEndingAtATickHasEnded drives the runner by hand at the
// defaults, where a request's limit is the next tick: a request that ended
// exactly at the tick has ended, by its answer or by its timeout, so a new
// one starts at that tick, and its result is the sample of that tick's round
// while the new request still runs (R2, R3). The requests are real ones;
// their own timers are held, so that on the fake clock nothing but the
// runner finds the limit that falls on the tick.
func TestR3RequestEndingAtATickHasEnded(t *testing.T) {
	// This subtest guards the order alone: the answer is reported before the
	// tick is handled, and the runner takes reports in before it ends
	// requests at their limit. TestE36TickHandledAfterTheLimit and the
	// real-clock test are the ones that tell a tick-counted limit from a
	// send-counted one.
	t.Run("by its answer", func(t *testing.T) {
		e := newEnv(t)
		e.holdRequestTimers()
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 3 * time.Second })
		r, _ := e.handRunner(spec)
		t0 := e.clock.Now()
		endAt := t0.Add(3 * time.Second)
		r.tick() // round 1 and request 1, whose limit is the next tick
		until(t, "request 1 at the broker", func() bool { return node.Counts().Redundancy == 1 })
		// ticker, round close, the held request timer, the broker's answer delay
		e.settle(4)
		// The answer and the tick fall together. Round 1 is still open, as when
		// the select saw the tick before the close timer.
		e.clock.Advance(3 * time.Second)
		until(t, "the report of request 1", func() bool { return len(e.p.events) == 1 })
		r.tick()
		// round 1 closes without the answer, which ended after its close at 2 s
		if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
			t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
		}
		until(t, "a request started at the tick", func() bool { return node.Counts().Redundancy == 2 })
		e.clock.Advance(2 * time.Second) // the close of round 2; its own request still runs
		r.atClose()
		// the answer was reported before the tick was handled: it stands, the
		// limit that falls on the same tick does not turn it into a timeout,
		// and it counts in the round of that tick
		r2 := e.sink.next(t)
		p1 := r2.Nodes[0].P1
		if r2.Number != 2 || !r2.Tick.Equal(endAt) || p1.Result != model.ResultOK || p1.Role != "Primary" ||
			p1.Duration != 3*time.Second || !p1.End.Equal(endAt) {
			t.Fatalf("round 2: number %d tick %v %+v, want the answer that ended at the tick", r2.Number, r2.Tick, p1)
		}
		if got := e.durations("a1", model.ProbeRedundancy); !sameDurations(got, 3) {
			t.Errorf("durations %v, want the one answer of 3 s", got)
		}
		if lines := e.logs.lines("level=WARN"); len(lines) != 0 {
			t.Errorf("WARN lines for an answer in time: %q", lines)
		}
		e.noViolations()
	})
	t.Run("by its timeout", func(t *testing.T) {
		e := newEnv(t)
		e.holdRequestTimers()
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true }) // no request is answered
		r, ns := e.handRunner(spec)
		t0 := e.clock.Now()
		limit := t0.Add(3 * time.Second)
		sl := &ns.slots[0]
		r.tick() // round 1 and request 1
		until(t, "request 1 at the broker", func() bool { return node.Counts().Redundancy == 1 })
		first := sl.inflight.id
		// Exactly the next tick, and the request has reported nothing. Round 1
		// is still open and waits for it, as when the select saw the tick
		// before the close timer.
		e.clock.Advance(3 * time.Second)
		r.tick()
		// round 1 closes without the result, which ended after its close at 2 s
		if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
			t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
		}
		until(t, "a request started at the tick", func() bool { return node.Counts().Redundancy == 2 })
		held := func(when string) {
			t.Helper()
			if u := sl.uncounted; u == nil || u.result != model.ResultTimeout || !u.start.Equal(t0) || !u.end.Equal(limit) {
				t.Errorf("%s: the timeout, ended at the tick, is not held: %+v", when, sl.uncounted)
			}
			if fl := sl.inflight; fl == nil || fl.id == first || !fl.tick.Equal(limit) || !fl.limit.Equal(limit.Add(3*time.Second)) {
				t.Errorf("%s: the request of the tick is not the one in flight: %+v", when, sl.inflight)
			}
		}
		held("after the tick")
		// The request that the runner ended sees the cancel and classes itself
		// as the timeout it is, ended at its limit, not as a request to drop.
		// Its report comes after the booking and changes nothing.
		late := e.takeReport()
		if late.id != first || late.res.cancelled || late.res.result != model.ResultTimeout ||
			!late.res.end.Equal(limit) || late.res.duration() != 3*time.Second {
			t.Errorf("the ended request reported %+v, want its timeout at the limit", late.res)
		}
		r.ended(late)
		held("after the late report")
		e.clock.Advance(2 * time.Second) // the close of round 2; its own request still runs
		r.atClose()
		r2 := e.sink.next(t)
		p1 := r2.Nodes[0].P1
		if r2.Number != 2 || !r2.Tick.Equal(limit) || p1.Result != model.ResultTimeout ||
			p1.Duration != 3*time.Second || !p1.End.Equal(limit) {
			t.Fatalf("round 2: number %d tick %v %+v, want the timeout that ended at the tick", r2.Number, r2.Tick, p1)
		}
		// booked once, by the runner: one observation and one WARN, with the
		// step the request had reached
		quiet()
		if got := e.durations("a1", model.ProbeRedundancy); !sameDurations(got, 3) {
			t.Errorf("durations %v, want the one timeout of 3 s", got)
		}
		lines := e.failLines("timeout")
		if len(lines) != 1 || !(strings.Contains(lines[0], "step=reply") || strings.Contains(lines[0], "step=send")) ||
			!strings.Contains(lines[0], "elapsed=3s") {
			t.Errorf("WARN lines %q, want one for the timeout", lines)
		}
		e.noViolations()
	})
}

// TestE63ReportAfterTheRunnerEndedTheRequest: a request has its result, an
// answer or a rejection, but its report reaches the runner only after the
// tick at its limit was handled. The runner booked the timeout there, and
// that is what the round, the histogram and the log say; the late report
// leaves no trace: no second observation, no WARN of its own, and for a
// rejection no ERROR and no backoff (R3, R6, E63).
func TestE63ReportAfterTheRunnerEndedTheRequest(t *testing.T) {
	cases := []struct {
		name   string
		script func(*fakebroker.Script)
		want   model.ProbeResult
	}{
		{"an answer", func(*fakebroker.Script) {}, model.ResultOK},
		{"a rejection", func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" }, model.ResultAuth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(tc.script)
			r, ns := e.handRunner(spec)
			t0 := e.clock.Now()
			limit := t0.Add(3 * time.Second)
			r.tick() // round 1 and request 1, which ends at once
			// Its report is held back, as when the request's goroutine is
			// descheduled between its result and its report.
			late := e.takeReport()
			if late.res.result != tc.want || late.res.end.After(limit) {
				t.Fatalf("request 1 came to %+v, want %v before its limit", late.res, tc.want)
			}
			node.Update(func(s *fakebroker.Script) { // request 2 is accepted and never answered
				s.Auth.Password = fakebroker.DefaultPassword
				s.Failure.Hang = true
			})
			e.clock.Advance(3 * time.Second)
			r.tick() // nothing is queued: the runner ends request 1 at its limit and starts request 2
			if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
				t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
			}
			until(t, "request 2 at the broker", func() bool { return node.Counts().Redundancy == 2 })
			// the report comes after the booking; then round 2 closes while
			// request 2 still runs
			r.ended(late)
			e.clock.Advance(2 * time.Second)
			r.atClose()
			r2 := e.sink.next(t)
			p1 := r2.Nodes[0].P1
			if r2.Number != 2 || p1.Result != model.ResultTimeout || p1.Duration != 3*time.Second || !p1.End.Equal(limit) {
				t.Fatalf("round 2: number %d %+v, want the booked timeout, ended at the limit", r2.Number, p1)
			}
			if ns.bo.active || !r2.Nodes[0].BackoffUntil.IsZero() {
				t.Errorf("a backoff began for a report that was dropped: %+v", ns.bo)
			}
			check := func(when string) {
				t.Helper()
				if got := e.durations("a1", model.ProbeRedundancy); !sameDurations(got, 3) {
					t.Errorf("%s: durations %v, want the one booked timeout of 3 s", when, got)
				}
				if warn, fail := e.logs.lines("level=WARN"), e.failLines("timeout"); len(warn) != 1 || len(fail) != 1 {
					t.Errorf("%s: WARN lines %q, want the one of the booked timeout", when, warn)
				}
				if lines := e.logs.lines("level=ERROR"); len(lines) != 0 {
					t.Errorf("%s: ERROR lines %q for a report that was dropped", when, lines)
				}
				for result, want := range map[string]float64{"pending": 1, "timeout": 1, "ok": 0, "auth": 0} {
					if got := e.probeCount("a1", "redundancy", result); got != want {
						t.Errorf("%s: probe_total %s %v, want %v", when, result, got, want)
					}
				}
			}
			check("at the close")
			quiet() // nothing of the dropped report arrives later
			check("a moment later")
			e.noViolations()
		})
	}
}

// TestR3AnswerAfterItsLimitIsATimeout: a request is judged by its own times.
// An answer that comes in after the limit, because the request's own timer
// was late, is the timeout that ended at the limit and not an answer, also
// when the request reports it itself: the sample, the one observation and
// the one WARN say so (R3, R5, E63).
func TestR3AnswerAfterItsLimitIsATimeout(t *testing.T) {
	e := newEnv(t)
	e.holdRequestTimers() // the request's own timer does not fire
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 4 * time.Second })
	r, _ := e.handRunner(spec)
	t0 := e.clock.Now()
	limit := t0.Add(3 * time.Second)
	r.tick() // round 1 and request 1
	until(t, "request 1 at the broker", func() bool { return node.Counts().Redundancy == 1 })
	// ticker, round close, the held request timer, the broker's answer delay
	e.settle(4)
	e.clock.Advance(4 * time.Second) // the answer, 1 s after the limit
	ev := e.takeReport()
	if res := ev.res; res.result != model.ResultTimeout || res.cancelled || !res.end.Equal(limit) ||
		res.duration() != 3*time.Second || res.fail == nil || !strings.Contains(res.fail.msg, "step reply") {
		t.Fatalf("request 1 reported %+v (%v), want the timeout at its limit", ev.res, ev.res.fail)
	}
	r.ended(ev) // round 1 waited for it and closes: the result ended after its close at 2 s
	if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
	}
	r.tick() // the tick of 3 s, handled 1 s late; request 2 is answered after the close
	until(t, "request 2 at the broker", func() bool { return node.Counts().Redundancy == 2 })
	e.clock.Advance(time.Second) // 5 s: the close of round 2
	r.atClose()
	r2 := e.sink.next(t)
	p1 := r2.Nodes[0].P1
	if r2.Number != 2 || p1.Result != model.ResultTimeout || p1.Role != "" || p1.Duration != 3*time.Second || !p1.End.Equal(limit) {
		t.Fatalf("round 2: number %d %+v, want the timeout of request 1, ended at its limit", r2.Number, p1)
	}
	if got := e.durations("a1", model.ProbeRedundancy); !sameDurations(got, 3) {
		t.Errorf("durations %v, want the one timeout of 3 s", got)
	}
	if lines := e.failLines("timeout"); len(lines) != 1 || !strings.Contains(lines[0], "step=reply") {
		t.Errorf("WARN lines %q, want one for the timeout at the step reply", lines)
	}
	if got := e.probeCount("a1", "redundancy", "ok"); got != 0 {
		t.Errorf("probe_total ok %v: the late answer was counted", got)
	}
	e.noViolations()
}

// TestE36RequestNotSentAfterItsLimit: a request whose limit is not after now
// sends nothing and arms no timer. Its result is the timeout that ended at
// the limit, with no duration, also when it was started after the limit: no
// duration is negative (E36).
func TestE36RequestNotSentAfterItsLimit(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec)
	now := e.clock.Now()
	timers := e.clock.Pending()
	for name, limit := range map[string]time.Time{"at": now, "after": now.Add(-1500 * time.Millisecond)} {
		res := nc.run(context.Background(), model.ProbeRedundancy, newReqState(limit), now)
		if res.result != model.ResultTimeout || res.cancelled || res.duration() != 0 || !res.end.Equal(limit) ||
			res.fail == nil || !res.fail.unsent {
			t.Errorf("started %s its limit: %+v (%v), want an unsent timeout of no duration", name, res, res.fail)
		}
	}
	quiet()
	if c := node.Counts(); c.Total != 0 || c.Connections != 0 {
		t.Errorf("the broker saw %+v, want nothing", c)
	}
	if n := e.clock.Pending(); n != timers {
		t.Errorf("%d timers, %d before: a request that was not sent armed one", n, timers)
	}
}

// TestE36TickHandledAfterTheLimit: a stall with a request in flight, at a
// timeout below the interval. The missed ticks are skipped and the latest one
// is handled more than the timeout late. The request in flight has ended at
// its limit and counts in its round; the request of the late tick is past its
// own limit and is not sent: the node's sample is a timeout of no duration,
// logged once as a request that was not sent and not as a failed probe. The
// tick after, handled in time, sends a request again (R3, E36).
func TestE36TickHandledAfterTheLimit(t *testing.T) {
	e := newEnv(t)
	e.holdRequestTimers() // the runner finds the limit of the request in flight
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	// E36: only a timeout below the interval can pass before its tick is
	// handled; the default equals the interval
	r, ns := e.handRunnerWith(func(p *model.ProbeSpec) { p.Semp.Timeout = time.Second }, spec)
	t0 := e.clock.Now()
	r.tick() // round 1 and request 1, limit 1 s
	until(t, "request 1 at the broker", func() bool { return node.Counts().Redundancy == 1 })
	// A stall: the ticks of 3 s and 6 s are missed, and the one of 6 s is
	// handled 1.5 s late, 0.5 s after the limit of the request it starts.
	e.clock.Advance(7500 * time.Millisecond)
	r.tick()
	r1 := e.sink.next(t)
	if p1 := r1.Nodes[0].P1; r1.Number != 1 || p1.Result != model.ResultTimeout || p1.Duration != time.Second || !p1.End.Equal(t0.Add(time.Second)) {
		t.Fatalf("round 1: number %d %+v, want the timeout of request 1, ended at its limit", r1.Number, p1)
	}
	r3 := e.sink.next(t)
	unsentAt := t0.Add(7 * time.Second)
	if p1 := r3.Nodes[0].P1; r3.Number != 3 || !r3.Tick.Equal(t0.Add(6*time.Second)) || p1.Result != model.ResultTimeout ||
		p1.Duration != 0 || !p1.End.Equal(unsentAt) {
		t.Fatalf("round 3: number %d tick %v %+v, want a timeout of no duration at the limit", r3.Number, r3.Tick, p1)
	}
	if fl := ns.slots[0].inflight; fl != nil {
		t.Errorf("a request is in flight after its limit: %+v", fl)
	}
	check := func(when string) {
		t.Helper()
		if got := node.Counts().Redundancy; got != 1 {
			t.Errorf("%s: %d requests at the broker, want request 1 only", when, got)
		}
		if got := e.durations("a1", model.ProbeRedundancy); !sameDurations(got, 1, 0) {
			t.Errorf("%s: durations %v, want 1 s and 0 s", when, got)
		}
		unsent := e.logs.lines("level=WARN", "semp request not sent", "class=timeout", "late=500ms", "elapsed=0s")
		if warn := e.logs.lines("level=WARN"); len(warn) != 2 || len(unsent) != 1 || len(e.failLines("timeout")) != 1 {
			t.Errorf("%s: WARN lines %q, want the timeout of request 1 and one line for the request not sent", when, warn)
		}
	}
	check("after the late tick")
	quiet()
	check("a moment later")
	e.clock.Advance(1500 * time.Millisecond) // 9 s: the next tick, handled in time
	r.tick()
	until(t, "a request at the tick handled in time", func() bool { return node.Counts().Redundancy == 2 })
	e.noViolations()
}

// TestE38ReloadKeepsTheLimitOfARequestInFlight: a reload that changes
// semp.timeout restarts the ticker at the commit. The request in flight
// keeps the limit it was started with; the new timeout applies to the next
// request (R27, E38).
func TestE38ReloadKeepsTheLimitOfARequestInFlight(t *testing.T) {
	e := newEnv(t)
	e.holdRequestTimers() // both limits fall on a round close: the runner alone finds them
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	until(t, "request 1 at the broker", func() bool { return node.Counts().Redundancy == 1 })
	e.clock.Advance(time.Second) // 1 s: request 1 runs, round 1 is open
	pr := e.probes()
	pr.Semp.Timeout = 5 * time.Second // E38: a changed timeout, the largest the bound of R3 allows
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}); err != nil {
		t.Fatal(err)
	}
	// the commit is a tick: round 1 closes and round 2 finds request 1 in flight
	if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
	}
	e.closeArmed(t0.Add(3 * time.Second)) // the result of round 1 comes before round 2 is open
	e.clock.Advance(2 * time.Second)      // 3 s: the limit request 1 was started with, and the close of round 2
	r2 := e.sink.next(t)
	p1 := r2.Nodes[0].P1
	if r2.Number != 2 || !r2.Tick.Equal(t0.Add(time.Second)) || p1.Result != model.ResultTimeout ||
		p1.Duration != 3*time.Second || !p1.End.Equal(t0.Add(3*time.Second)) {
		t.Fatalf("round 2: number %d tick %v %+v, want the timeout at the old limit of 3 s", r2.Number, r2.Tick, p1)
	}
	e.clock.Advance(time.Second) // 4 s: the tick after the commit starts request 2, limit 4 s + 5 s
	until(t, "request 2 at the broker", func() bool { return node.Counts().Redundancy == 2 })
	e.closeArmed(t0.Add(6 * time.Second))
	e.clock.Advance(2 * time.Second) // 6 s: the close of round 3
	if r3 := e.sink.next(t); r3.Number != 3 || r3.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 3: number %d %+v, want pending", r3.Number, r3.Nodes[0].P1)
	}
	e.clock.Advance(time.Second) // 7 s: the tick; request 2 still runs under the new timeout
	e.closeArmed(t0.Add(9 * time.Second))
	e.clock.Advance(2 * time.Second) // 9 s: the limit of request 2, and the close of round 4
	r4 := e.sink.next(t)
	p1 = r4.Nodes[0].P1
	if r4.Number != 4 || p1.Result != model.ResultTimeout || p1.Duration != 5*time.Second || !p1.End.Equal(t0.Add(9*time.Second)) {
		t.Fatalf("round 4: number %d %+v, want the timeout at the new limit, tick + 5 s", r4.Number, p1)
	}
	if got := node.Counts().Redundancy; got != 2 {
		t.Errorf("%d requests, want none started at 7 s while request 2 ran", got)
	}
	e.noViolations()
}

// TestR4PageLoopEndedAtItsLimit: in dr mode a P2a request that the runner
// ends at its limit while it waits for its second page is a `timeout`. What
// it read of the first page is dropped, and the next request starts again
// from the first page (R3, R4).
func TestR4PageLoopEndedAtItsLimit(t *testing.T) {
	e := newEnv(t)
	e.holdRequestTimers() // the runner alone finds the limit
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp)}
		s.Paging = fakebroker.Paging{PageSize: 1}
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, FromPage: 1, Hang: true} // the second page never comes
	})
	t0 := e.clock.Now()
	e.start(model.ModeDR, []string{"v1", "v2"}, spec)
	asked := func(requests int) func() bool {
		return func() bool {
			c := node.Counts()
			return c.MessageVPN == requests && c.Pages == requests && len(e.durations("a1", model.ProbeRedundancy)) == requests
		}
	}
	until(t, "the second page asked for and the P1 answer booked", asked(1))
	e.clock.Advance(2 * time.Second) // the close of round 1
	r1 := e.sink.next(t)
	if n := r1.Nodes[0]; r1.Number != 1 || n.P1.Result != model.ResultOK || n.P2a.Result != model.ResultPending {
		t.Fatalf("round 1: number %d %+v", r1.Number, n)
	}
	e.clock.Advance(time.Second) // 3 s: the tick, and the limit of the P2a request
	until(t, "the next P2a request at its second page", asked(2))
	e.clock.Advance(2 * time.Second) // the close of round 2
	r2 := e.sink.next(t)
	p2a := r2.Nodes[0].P2a
	if r2.Number != 2 || r2.Nodes[0].P1.Result != model.ResultOK || p2a.Result != model.ResultTimeout ||
		len(p2a.Entries) != 0 || p2a.Duration != 3*time.Second || !p2a.End.Equal(t0.Add(3*time.Second)) {
		t.Fatalf("round 2: number %d %+v, want the timeout without a reading", r2.Number, r2.Nodes[0])
	}
	var pages []int
	for _, rq := range node.Requests() {
		if rq.Kind == model.ProbeMessageVPN {
			pages = append(pages, rq.Page)
		}
	}
	if len(pages) != 4 || pages[0] != 0 || pages[1] != 1 || pages[2] != 0 || pages[3] != 1 {
		t.Errorf("P2a pages asked %v, want the first and the second page, twice", pages)
	}
	// booked once: the cancelled page loop reports its timeout after the
	// runner booked it, and that report leaves no trace
	quiet()
	if got := e.durations("a1", model.ProbeMessageVPN); !sameDurations(got, 3) {
		t.Errorf("P2a durations %v, want the one timeout of 3 s", got)
	}
	lines := e.logs.lines("level=WARN")
	if len(lines) != 1 || len(e.logs.lines("semp probe failed", "probe=message-vpn", "class=timeout", "page=2")) != 1 {
		t.Errorf("WARN lines %q, want one for the P2a timeout at page 2", lines)
	}
	e.noViolations()
}

// TestReloadToHAModeDropsP2a: `mode` needs a restart and the state store
// refuses a reload that changes it (design 7, E13), but the prober takes the
// settings it is given. A reload into ha mode cancels the P2a request in
// flight and drops its result; the open round no longer waits for it. Back
// in dr mode the first round asks P2a afresh and counts nothing left over
// (R27).
func TestReloadToHAModeDropsP2a(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v", model.LocalStatusUp)}
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, Hang: true}
	})
	vpns := []model.VPNSpec{{Name: "v"}}
	e.start(model.ModeDR, []string{"v"}, spec)
	until(t, "the P2a request at the broker and the P1 answer booked", func() bool {
		return node.Counts().MessageVPN == 1 && len(e.durations("a1", model.ProbeRedundancy)) == 1
	})
	// round 1 is open and waits for the P2a request only
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	r1 := e.sink.next(t) // it waited only for what the reload dropped, and closes
	if n := r1.Nodes[0]; r1.Number != 1 || n.HasP2a || n.P1.Result != model.ResultOK {
		t.Fatalf("round 1: number %d %+v, want the P1 answer and no P2a", r1.Number, n)
	}
	r2 := e.tickRound(3 * time.Second) // ha mode: P1 only
	if n := r2.Nodes[0]; r2.Number != 2 || n.HasP2a || n.P1.Result != model.ResultOK {
		t.Fatalf("round 2: number %d %+v, want the P1 answer and no P2a", r2.Number, n)
	}
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{} })
	if err := e.p.Reload(Settings{Mode: model.ModeDR, Nodes: []model.NodeSpec{spec}, VPNs: vpns, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	r3 := e.tickRound(3 * time.Second) // dr mode again: a P2a request of this round
	if n := r3.Nodes[0]; r3.Number != 3 || !n.HasP2a || n.P2a.Result != model.ResultOK || len(n.P2a.Entries) != 1 {
		t.Fatalf("round 3: number %d %+v, want this round's own P2a answer", r3.Number, n)
	}
	// the dropped request was neither measured nor logged, then or later
	quiet()
	if got := e.durations("a1", model.ProbeMessageVPN); len(got) != 1 {
		t.Errorf("P2a durations %v, want the one of round 3", got)
	}
	if lines := e.logs.lines("level=WARN"); len(lines) != 0 {
		t.Errorf("WARN lines %q for a request that the reload dropped", lines)
	}
	if got := node.Counts().MessageVPN; got != 2 {
		t.Errorf("%d P2a requests, want one in round 1 and one in round 3", got)
	}
	e.noViolations()
}

// TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock: on a real clock a request
// is sent a little after its tick. Its limit is counted from the tick all the
// same, so with the timeout equal to the interval (the defaults, H39) it has
// ended at the next tick and a new request starts there: a node that never
// answers is asked once per tick. A limit counted from the send fell just
// after the next tick, and such a node was asked every second tick (R3, R10).
func TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1") // its hang waits on the fake clock, which never moves here
	node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true })
	d := e.p.d
	d.Clock = model.NewSystemClock()
	rounds := make(chan uint64, 256)
	d.Sink = func(r model.RoundResult) {
		if r.Synthetic {
			return
		}
		// shown to the watchdog as published, as the state store does
		e.snaps.setRound(model.Round{Number: r.Number, Tick: r.Tick, Published: d.Clock.Now()})
		select {
		case rounds <- r.Number:
		default: // never blocks the runner
		}
	}
	q, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(q.Close)
	// The defaults scaled down: timeout == interval. The validation ranges
	// are the config package's; with an interval under 1 s every round closes
	// at once, which does not matter here: only the requests are counted.
	pr := e.probes()
	pr.Interval, pr.Semp.Timeout = 200*time.Millisecond, 200*time.Millisecond
	if err := q.Start(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}); err != nil {
		t.Fatal(err)
	}
	const ticks = 10
	for n := 0; n < ticks; n++ {
		select {
		case <-rounds:
		case <-time.After(testkit.Wait):
			t.Fatalf("round %d did not arrive", n+1)
		}
	}
	// One request per tick: `ticks` of them, less the one of the latest tick
	// when it is still on its way. A limit counted from the send gave one per
	// two ticks: 5, or 6 when a further tick had started. So 7 is the least
	// count that only one request per tick can give, and it leaves room for
	// three requests that a loaded machine did not get to the broker within
	// their 200 ms, which is what made a tighter bound flake.
	if got := node.Counts().Redundancy; got < 7 {
		t.Errorf("%d requests in %d ticks, want at least 7: one per tick", got, ticks)
	}
}

// endOne takes the next ended request off the event queue and hands it to a
// runner that is driven by hand.
func (r *runner) endOne(t *testing.T) {
	t.Helper()
	select {
	case ev := <-r.p.events:
		r.ended(ev)
	case <-time.After(testkit.Wait):
		t.Fatal("no request ended within the deadline")
	}
}

// TestSchedulerSkipsMissedTicks: after a stall of several intervals the
// missed ticks are skipped, not replayed, and the tick time is a scheduled
// tick; a skipped tick uses up its number.
func TestSchedulerSkipsMissedTicks(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()})
	if err != nil {
		t.Fatal(err)
	}
	r := newRunner(e.p, cfg)
	t.Cleanup(r.ticker.Stop)
	t0 := e.clock.Now()
	r.tick()
	r.endOne(t) // the request ends and the round closes at once
	first := e.sink.next(t)
	if first.Number != 1 || !first.Tick.Equal(t0) {
		t.Fatalf("first %+v", first)
	}
	e.clock.Advance(10*time.Second + 400*time.Millisecond) // a stall: ticks at 3, 6, 9 were missed
	r.tick()
	r.endOne(t)
	second := e.sink.next(t)
	want := t0.Add(9 * time.Second)
	if second.Number != 4 || !second.Tick.Equal(want) {
		t.Errorf("second: number %d tick %v, want number 4 at t0+9s", second.Number, second.Tick)
	}
	r.tick() // the same tick again: no replay
	e.sink.none(t)
}

// TestR27ReloadAppliesAtNextTick: a reload with a changed interval restarts
// the ticker at the commit (a first tick at once, numbers keep growing); one
// without such a change takes over at the next tick; a changed identity
// cancels the request in flight and drops its result.
func TestR27Reload(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec)
	if r := e.sink.next(t); r.Number != 1 {
		t.Fatalf("round %d", r.Number)
	}
	e.settle(3)
	pr := e.probes()
	pr.Interval = 4 * time.Second
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}); err != nil {
		t.Fatal(err)
	}
	r2 := e.sink.next(t) // the restarted ticker: the first tick is at the commit
	if r2.Number != 2 || !r2.Tick.Equal(testkit.DefaultStart()) {
		t.Errorf("round after reload: number %d tick %v", r2.Number, r2.Tick)
	}
	e.settle(3)
	beats := e.runner.count()
	e.clock.Advance(4 * time.Second)
	e.waitBeat(beats + 1)
	r3 := e.sink.next(t)
	wantTick := testkit.DefaultStart().Add(4 * time.Second)
	if r3.Number != 3 || !r3.Tick.Equal(wantTick) {
		t.Errorf("round %d tick %v: the new interval applies", r3.Number, r3.Tick)
	}
	if node.Counts().Redundancy != 3 {
		t.Errorf("requests %d", node.Counts().Redundancy)
	}
	// a rejected reload keeps the running set
	pr.Semp.UsernameFile = e.userF + ".missing"
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}); err == nil {
		t.Error("a reload with a missing credential file was accepted")
	}
}

// TestR27VPNAddedDuringARound: a reload adds a VPN while a round is open. The
// requests of that round were started before it and asked about the old list,
// also the one that is answered after the reload: their results have no entry
// for the added VPN, which is not the same as an absent one. The next round
// asks about it.
func TestR27VPNAddedDuringARound(t *testing.T) {
	e := newEnv(t)
	n1, s1 := e.startNode("a", "a1")
	n2, s2 := e.startNode("b", "b1")
	for _, n := range []*fakebroker.Node{n1, n2} {
		n.Update(func(s *fakebroker.Script) {
			s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v", model.LocalStatusUp), fakebroker.NewVPN("w", model.LocalStatusUp)}
		})
	}
	n2.Update(func(s *fakebroker.Script) { s.Failure.Delay = time.Second })
	e.start(model.ModeDR, []string{"v"}, s1, s2)
	until(t, "the answers of a1", func() bool {
		return len(e.durations("a1", model.ProbeRedundancy)) == 1 && len(e.durations("a1", model.ProbeMessageVPN)) == 1
	})
	// ticker, DNS timer, watchdog, two request timers and two answer delays of b1, round close
	e.settle(8)
	vpns := []model.VPNSpec{{Name: "v"}, {Name: "w"}}
	if err := e.p.Reload(Settings{Mode: model.ModeDR, Nodes: []model.NodeSpec{s1, s2}, VPNs: vpns, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	n2.Update(func(s *fakebroker.Script) { s.Failure.Delay = 0 })
	e.clock.Advance(time.Second) // b1 answers
	check := func(r model.RoundResult, number uint64, want ...model.VPNName) {
		t.Helper()
		if r.Number != number || len(r.Nodes) != 2 {
			t.Fatalf("round %d with %d nodes, want round %d with 2", r.Number, len(r.Nodes), number)
		}
		for _, nr := range r.Nodes {
			var got []model.VPNName
			for _, entry := range nr.P2a.Entries {
				got = append(got, entry.VPN)
			}
			if nr.P2a.Result != model.ResultOK || !slices.Equal(got, want) {
				t.Errorf("round %d, node %s: %s with entries for %v, want ok for %v", number, nr.Node, nr.P2a.Result, got, want)
			}
		}
	}
	check(e.sink.next(t), 1, "v")
	e.settle(3)
	check(e.tickRound(2*time.Second), 2, "v", "w")
	e.noViolations()
}

// TestR27IdentityChangeCancelsAndDrops: a request in flight for a node whose
// identity changed is cancelled and its result dropped; an unchanged node's
// request runs on and counts.
func TestR27IdentityChangeCancelsAndDrops(t *testing.T) {
	e := newEnv(t)
	n1, s1 := e.startNode("a", "a1")
	n2, s2 := e.startNode("a", "a2")
	for _, n := range []*fakebroker.Node{n1, n2} {
		n.Update(func(s *fakebroker.Script) { s.Failure.Delay = 2500 * time.Millisecond })
	}
	e.start(model.ModeHA, nil, s1, s2)
	// ticker, DNS timer, watchdog, two request timers, two answer delays, round close
	e.settle(8)
	s1.ProbeHost = "127.0.0.1" // a changed identity (E29)
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{s1, s2}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	e.settle(6) // a1's request was cancelled; a2's runs on
	e.clock.Advance(2 * time.Second)
	r1 := e.sink.next(t)
	if len(r1.Nodes) != 1 || r1.Nodes[0].Node.Name != "a2" || r1.Nodes[0].P1.Result != model.ResultPending {
		t.Fatalf("round 1 %+v", r1.Nodes)
	}
	beats := e.runner.count()
	e.clock.Advance(500 * time.Millisecond) // a2's answer ends
	e.waitBeat(beats + 1)
	e.settle(3)
	e.clock.Advance(500 * time.Millisecond) // round 2
	e.settle(8)
	e.clock.Advance(2 * time.Second)
	r2 := e.sink.next(t)
	got := map[model.NodeName]model.ProbeResult{}
	for _, nr := range r2.Nodes {
		got[nr.Node.Name] = nr.P1.Result
	}
	if len(r2.Nodes) != 2 || got["a2"] != model.ResultOK || got["a1"] != model.ResultPending {
		t.Errorf("round 2: %v", got)
	}
	// Each result says which identity was asked, so that the store can tell.
	if a1, _ := r2.Node(s1.ID()); a1.Spec != s1 {
		t.Errorf("a1 was asked as %+v, want the changed identity %+v", a1.Spec, s1)
	}
	if a2, _ := r1.Node(s2.ID()); a2.Spec != s2 {
		t.Errorf("a2 was asked as %+v, want %+v", a2.Spec, s2)
	}
	if n := e.probeCount("a1", "redundancy", "ok"); n != 0 {
		t.Errorf("the dropped request of a1 was counted: %v", n)
	}
	e.noViolations()
}

// TestOneNodeSiteAndAddresses: a one-node site is asked like any node, and
// the round result carries the cached addresses of the node once the DNS
// task has resolved them.
func TestOneNodeSiteAndAddresses(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("b", "b1")
	e.start(model.ModeDR, []string{"v"}, spec)
	r := e.sink.next(t)
	if len(r.Nodes) != 1 || r.Nodes[0].P1.Result != model.ResultOK || r.Nodes[0].P2a.Result != model.ResultOK {
		t.Fatalf("%+v", r.Nodes)
	}
	if c := node.Counts(); c.Redundancy != 1 || c.MessageVPN != 1 {
		t.Errorf("counts %+v", c)
	}
}

var _ = netip.Addr{}
