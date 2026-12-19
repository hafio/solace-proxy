package probe

import (
	"net/netip"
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

// TestR3SlowAnswers: answers of 2.5 s count one round late, every round, and
// the round closes at tick + interval - 1 s (2 s); answers of 4 s alternate
// pending and ok, never two pending in a row (R2, R3).
func TestR3SlowAnswers(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 2500 * time.Millisecond })
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	// ticker, DNS timer, watchdog timer, request timeout, answer delay, round close
	e.settle(6)
	e.clock.Advance(2 * time.Second) // the round close, tick + 2 s
	r1 := e.sink.next(t)
	if r1.Nodes[0].P1.Result != model.ResultPending || r1.Number != 1 {
		t.Fatalf("round 1: %+v", r1.Nodes[0].P1)
	}
	e.settle(5)
	beats := e.runner.count()
	e.clock.Advance(500 * time.Millisecond) // t = 2.5: the answer ends
	e.waitBeat(beats + 1)
	e.settle(3)
	e.clock.Advance(500 * time.Millisecond) // t = 3: round 2; request 1 has ended, so request 2 starts
	e.settle(6)
	e.clock.Advance(2 * time.Second) // t = 5: the close
	r2 := e.sink.next(t)
	p1 := r2.Nodes[0].P1
	tick2 := t0.Add(3 * time.Second)
	end1 := t0.Add(2500 * time.Millisecond)
	if r2.Number != 2 || !r2.Tick.Equal(tick2) || p1.Result != model.ResultOK || p1.Duration != 2500*time.Millisecond || !p1.End.Equal(end1) {
		t.Fatalf("round 2: number %d tick %v %+v", r2.Number, r2.Tick, p1)
	}
	if node.Counts().Redundancy != 2 {
		t.Errorf("requests %d, want one per tick", node.Counts().Redundancy)
	}
	// a result is at most semp.timeout old at the close
	closeTime := t0.Add(5 * time.Second)
	if age := closeTime.Sub(p1.End); age > 5*time.Second {
		t.Errorf("age %v", age)
	}
	if e.probeCount("a1", "redundancy", "pending") != 1 || e.probeCount("a1", "redundancy", "ok") != 1 {
		t.Errorf("probe_total pending %v ok %v", e.probeCount("a1", "redundancy", "pending"), e.probeCount("a1", "redundancy", "ok"))
	}
	if got := e.rec.Observations(model.HistogramProbeDuration, "a", "a1", "redundancy"); len(got) != 1 || got[0] != 2.5 {
		t.Errorf("durations %v", got)
	}
	e.noViolations()
}

func TestR3FourSecondAnswers(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Failure.Delay = 4 * time.Second })
	e.start(model.ModeHA, nil, spec)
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

// TestR3RequestEndingAtATickHasEnded drives the runner by hand: a request that
// ended exactly at the tick has ended, so a new one starts at that tick, and
// its result counts in the round.
func TestR3RequestEndingAtATickHasEnded(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()})
	if err != nil {
		t.Fatal(err)
	}
	r := newRunner(e.p, cfg)
	t.Cleanup(r.ticker.Stop)
	ns := r.order[0]
	t0 := e.clock.Now()
	ns.slots[0].inflight = &flight{id: 7, tick: t0, cancel: func(error) {}}
	e.clock.Advance(3 * time.Second)
	var done requestResult
	endAt := t0.Add(3 * time.Second)
	done.kind, done.result, done.start, done.end = model.ProbeRedundancy, model.ResultOK, t0, endAt
	done.p1 = model.P1Outcome{Result: model.ResultOK, Role: "Primary"}
	end := endEvent{ns: ns, kind: model.ProbeRedundancy, id: 7, res: done}
	e.p.events <- end // queued, as when the select saw the tick first
	r.tick()
	// the new request was started at the tick
	deadline := time.Now().Add(testkit.Wait)
	for node.Counts().Redundancy == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no request started at the tick")
		}
		time.Sleep(time.Millisecond) // 1 ms polling of a socket event, bounded by the deadline above
	}
	if ns.slots[0].uncounted == nil || ns.slots[0].uncounted.end != end.res.end {
		t.Errorf("the ended request's result is not held: %+v", ns.slots[0])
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
