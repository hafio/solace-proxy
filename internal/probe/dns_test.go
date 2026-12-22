package probe

import (
	"net/netip"
	"runtime"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// until spins, without sleeping, until cond holds; it fails the test after
// the deadline.
func until(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		runtime.Gosched()
	}
}

func (e *env) startWithRefresh(refresh time.Duration, nodes ...model.NodeSpec) {
	e.t.Helper()
	pr := e.probes()
	pr.DNSRefresh = refresh
	if err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: nodes, Probes: pr}); err != nil {
		e.t.Fatal(err)
	}
}

// TestDNSTaskKeepsLastGood: the task resolves at start; a failed lookup keeps
// the last good addresses, logs a WARN and does not stall a round.
func TestDNSTaskKeepsLastGood(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	spec.Host = "broker-a1.example.internal"
	loop := netip.MustParseAddr("127.0.0.1")
	e.res.set("broker-a1.example.internal", loop)
	// R28: the refresh is under (fall + 1) * interval (9 s), so that the jump
	// of the clock to it is not a silence the watchdog marks
	e.startWithRefresh(6*time.Second, spec)
	r1 := e.sink.next(t)
	if r1.Nodes[0].P1.Result != model.ResultOK {
		t.Fatalf("%+v", r1.Nodes[0].P1)
	}
	ns := e.p.nodeStates()[0]
	until(t, "the first lookup", ns.addrs.resolved)
	e.res.set("broker-a1.example.internal") // the name now answers with no address
	// The DNS task's refresh timer: the count alone can be met by the timer of
	// the lookup that is just ending. Then ticker, DNS timer, watchdog timer.
	e.timerMade(6 * time.Second)
	e.settle(3)
	e.clock.Advance(6 * time.Second)
	until(t, "the WARN of the failed lookup", func() bool { return len(e.logs.lines("level=WARN", "dns lookup failed")) == 1 })
	snap := ns.addrs.snapshot()
	if len(snap.Host) != 1 || snap.Host[0] != loop || snap.LastError == "" || snap.LastGood.IsZero() {
		t.Errorf("addresses %+v", snap)
	}
	if n := len(e.logs.lines("level=ERROR", "never resolved")); n != 0 {
		t.Errorf("the name had resolved: %d ERROR lines", n)
	}
	// a round still runs on the cached address (the fake clock may have fired
	// several ticks while it advanced, so look for a round that answered)
	for {
		r2 := e.sink.next(t)
		if r2.Nodes[0].P1.Result == model.ResultOK {
			if len(r2.Nodes[0].Addresses.Host) != 1 {
				t.Errorf("round after the failed lookup: %+v", r2.Nodes[0])
			}
			break
		}
	}
}

// TestDNSNeverResolved: a node whose name never resolved fails with connect
// and the task logs a WARN and an ERROR (SC30).
func TestDNSNeverResolved(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	spec.Host = "nowhere.example.internal"
	e.startWithRefresh(time.Minute, spec)
	r := e.sink.next(t)
	if r.Nodes[0].P1.Result != model.ResultConnect {
		t.Errorf("%+v", r.Nodes[0].P1)
	}
	until(t, "the ERROR", func() bool { return len(e.logs.lines("level=ERROR", "node name never resolved")) == 1 })
	if n := len(e.logs.lines("level=WARN", "dns lookup failed")); n != 1 {
		t.Errorf("%d WARN lines", n)
	}
}

// TestDNSBlockedLookupCannotStallARound: a resolver that blocks costs its
// own node a pending round and nothing else.
func TestDNSBlockedLookupCannotStallARound(t *testing.T) {
	e := newEnv(t)
	_, a := e.startNode("a", "a1")
	_, b := e.startNode("a", "a2")
	b.Host = "slow.example.internal"
	e.res.setBlock("slow.example.internal", true)
	e.startWithRefresh(time.Minute, a, b)
	e.waitBeat(1) // a1's request ended
	// ticker, watchdog, the DNS lookup deadline, a2's request deadline, round close
	e.settle(5)
	e.clock.Advance(2 * time.Second)
	r := e.sink.next(t)
	got := map[model.NodeName]model.ProbeResult{}
	for _, nr := range r.Nodes {
		got[nr.Node.Name] = nr.P1.Result
	}
	if got["a1"] != model.ResultOK || got["a2"] != model.ResultPending {
		t.Errorf("%v", got)
	}
}
