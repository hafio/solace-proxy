package probe

import (
	"net/netip"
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
	got := e.rec.Observations(model.HistogramProbeDuration, "a", "a1", "redundancy")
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
	// each timed-out request is logged and measured once, by whoever saw its
	// limit first, the runner at the tick or the request's own timer
	until(t, "one WARN per timed-out request", func() bool { return len(e.failLines("timeout")) == rounds })
	got := e.rec.Observations(model.HistogramProbeDuration, "a", "a1", "redundancy")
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
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()})
	if err != nil {
		e.t.Fatal(err)
	}
	r := newRunner(e.p, cfg)
	e.t.Cleanup(r.ticker.Stop)
	return r, r.order[0]
}

// TestR3RequestEndingAtATickHasEnded drives the runner by hand at the
// defaults, where a request's limit is the next tick: a request that ended
// exactly at the tick has ended, by its answer or by its timeout, so a new
// one starts at that tick (R3).
func TestR3RequestEndingAtATickHasEnded(t *testing.T) {
	t.Run("by its answer", func(t *testing.T) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		r, ns := e.handRunner(spec)
		t0 := e.clock.Now()
		endAt := t0.Add(3 * time.Second)
		ns.slots[0].inflight = &flight{id: 7, tick: t0, start: t0, limit: endAt, cancel: func(error) {}}
		e.clock.Advance(3 * time.Second)
		var done requestResult
		done.kind, done.result, done.start, done.end = model.ProbeRedundancy, model.ResultOK, t0, endAt
		done.p1 = model.P1Outcome{Result: model.ResultOK, Role: "Primary"}
		e.p.events <- endEvent{ns: ns, kind: model.ProbeRedundancy, id: 7, res: done} // queued, as when the select saw the tick first
		r.tick()
		until(t, "a request started at the tick", func() bool { return node.Counts().Redundancy == 1 })
		// the answer was reported before the tick was handled: it stands, the
		// limit that falls on the same tick does not turn it into a timeout
		if u := ns.slots[0].uncounted; u == nil || u.result != model.ResultOK || !u.end.Equal(endAt) {
			t.Errorf("the ended request's answer is not held: %+v", ns.slots[0])
		}
	})
	t.Run("by its timeout", func(t *testing.T) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Failure.Hang = true }) // the new request stays in flight
		r, ns := e.handRunner(spec)
		t0 := e.clock.Now()
		limit := t0.Add(3 * time.Second)
		var cause error
		sl := &ns.slots[0]
		sl.inflight = &flight{id: 7, tick: t0, start: t0, limit: limit, cancel: func(err error) { cause = err }}
		// round 1 is still open and waits for the request, as when the select
		// saw the tick before the close timer
		rd := &openRound{number: 1, tick: t0, closeAt: t0.Add(2 * time.Second), mode: model.ModeHA, nodes: r.order}
		rd.waiting = map[*slot]*nodeState{sl: ns}
		r.round = rd
		e.clock.Advance(3 * time.Second) // exactly the next tick, and the request has reported nothing
		r.tick()
		if _, ok := cause.(deadlineError); !ok {
			t.Errorf("the request was cancelled with cause %v, want the timeout", cause)
		}
		// round 1 closes without the result, which ended after its close at 2 s
		if r1 := e.sink.next(t); r1.Number != 1 || r1.Nodes[0].P1.Result != model.ResultPending {
			t.Fatalf("round 1: number %d %+v, want pending", r1.Number, r1.Nodes[0].P1)
		}
		until(t, "a request started at the tick", func() bool { return node.Counts().Redundancy == 1 })
		held := func(when string) {
			t.Helper()
			if u := sl.uncounted; u == nil || u.result != model.ResultTimeout || !u.start.Equal(t0) || !u.end.Equal(limit) {
				t.Errorf("%s: the timeout, ended at the tick, is not held: %+v", when, sl.uncounted)
			}
			if fl := sl.inflight; fl == nil || fl.id == 7 || !fl.tick.Equal(limit) || !fl.limit.Equal(limit.Add(3*time.Second)) {
				t.Errorf("%s: the request of the tick is not the one in flight: %+v", when, sl.inflight)
			}
		}
		held("after the tick")
		// whatever the expired request's goroutine reports afterwards changes nothing
		var late requestResult
		late.kind, late.result, late.start, late.end = model.ProbeRedundancy, model.ResultOK, t0, limit
		r.ended(endEvent{ns: ns, kind: model.ProbeRedundancy, id: 7, res: late})
		held("after the late report")
	})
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
	// when it is still on its way. One per two ticks is half of that, and at
	// most one more when a further tick has started.
	if got := node.Counts().Redundancy; got < ticks-2 {
		t.Errorf("%d requests in %d ticks, want one per tick", got, ticks)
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
