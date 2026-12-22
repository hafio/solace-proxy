package probe

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// denyAll is a LogLimiter that never lets a rate-limited line through.
type denyAll struct{}

func (denyAll) Allow(string) bool { return false }

// TestDepsValidateNamesTheField: every missing dependency is named in the
// error, so the human knows what app forgot to pass.
func TestDepsValidateNamesTheField(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		field  string
		mutate func(*Deps)
	}{
		{"Clock", func(d *Deps) { d.Clock = nil }},
		{"Recorder", func(d *Deps) { d.Recorder = nil }},
		{"Logger", func(d *Deps) { d.Logger = nil }},
		{"Limiter", func(d *Deps) { d.Limiter = nil }},
		{"Resolver", func(d *Deps) { d.Resolver = nil }},
		{"Snapshots", func(d *Deps) { d.Snapshots = nil }},
		{"RunnerBeat", func(d *Deps) { d.RunnerBeat = nil }},
		{"WatchdogBeat", func(d *Deps) { d.WatchdogBeat = nil }},
		{"Sink", func(d *Deps) { d.Sink = nil }},
	}
	for _, tc := range cases {
		d := e.p.d
		tc.mutate(&d)
		if _, err := New(d); err == nil || !strings.Contains(err.Error(), "dependency "+tc.field+" is missing") {
			t.Errorf("%s: error %v", tc.field, err)
		}
	}
	if err := e.p.d.validate(); err != nil {
		t.Errorf("a complete Deps was refused: %v", err)
	}
}

// TestDeadlineErrorText: the cancel cause of a timed-out request reads as the
// timeout it is.
func TestDeadlineErrorText(t *testing.T) {
	if got := (deadlineError{}).Error(); !strings.Contains(got, "semp.timeout") {
		t.Errorf("text %q", got)
	}
}

// TestRateLimitedLinesStaySilentWhenDenied: with a limiter that denies, the
// WARN lines of failure, unknown activity and duplicate VPN are not written
// and the results are the same as ever.
func TestRateLimitedLinesStaySilentWhenDenied(t *testing.T) {
	e := newEnv(t)
	e.p.d.Limiter = denyAll{}
	node, spec := e.startNode("a", "a1")

	node.Update(func(s *fakebroker.Script) { s.Failure.HTTPStatus = 503 })
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultHTTP {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	e.p.logFailure(spec, model.ProbeRedundancy, res.fail, res.duration())

	node.Update(func(s *fakebroker.Script) {
		s.Failure = fakebroker.Failure{}
		s.Redundancy.PrimaryActivity = "Odd Activity Text"
	})
	res = e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultOK || res.p1.PrimaryActivity != "Odd Activity Text" {
		t.Fatalf("%v %+v", res.fail, res.p1)
	}

	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{
			fakebroker.NewVPN("dup", model.LocalStatusUp), fakebroker.NewVPN("dup", model.LocalStatusDown),
		}
	})
	res = e.run(e.client(spec, "dup"), model.ProbeMessageVPN)
	if res.result != model.ResultOK || got1(res).LocalStatus != "Up" || res.malformed != 1 {
		t.Fatalf("%v %v %+v", res.result, res.fail, res.p2a)
	}
	if lines := e.logs.lines("level=WARN"); len(lines) != 0 {
		t.Errorf("lines written although the limiter denied: %q", lines)
	}
}

// failingLoad is a LoadSecret that reads the first n files and then fails, as
// credential files that go away after the load do.
func failingLoad(n int32) func(string) (secret.Secret, error) {
	var calls atomic.Int32
	return func(path string) (secret.Secret, error) {
		if calls.Add(1) > n {
			return secret.Secret{}, os.ErrPermission
		}
		return secret.LoadFile(path)
	}
}

// TestCredentialFileErrorsDuringBackoff: when the credential files cannot be
// read after a rejection, the re-read at the rejection and the hash check at
// each tick log a WARN (the latter rate-limited) and the backoff goes on.
func TestCredentialFileErrorsDuringBackoff(t *testing.T) {
	for _, deny := range []bool{false, true} {
		name := "allowed"
		if deny {
			name = "denied"
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.p.d.LoadSecret = failingLoad(2) // the load at Start reads the two files
			if deny {
				e.p.d.Limiter = denyAll{}
			}
			node, spec := e.startNode("a", "a1")
			node.Update(func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" })
			e.start(model.ModeHA, nil, spec)
			if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultAuth {
				t.Fatalf("%+v", r.Nodes[0].P1)
			}
			if n := len(e.logs.lines("level=WARN", "could not be re-read")); n != 1 {
				t.Errorf("%d WARN lines about the re-read at the rejection, want 1", n)
			}
			e.settle(3)
			r := e.tickRound(3 * time.Second)
			if r.Nodes[0].P1.Result != model.ResultAuth {
				t.Fatalf("%+v", r.Nodes[0].P1)
			}
			got := len(e.logs.lines("level=WARN", "during the auth backoff"))
			if deny && got != 0 || !deny && got != 1 {
				t.Errorf("%d WARN lines about the credential files, deny=%v", got, deny)
			}
			e.assertNoSecrets()
		})
	}
}

// TestLifecycleAfterClose: Start after Close and Reload during shutdown are
// refused with an error and start nothing.
func TestLifecycleAfterClose(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	e.p.Close()
	s := Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}
	if err := e.p.Start(s); err == nil {
		t.Error("Start after Close was accepted")
	}
	// a Prober whose root context is done while it still counts as started:
	// Reload must not block on a runner that is gone
	q, err := New(e.p.d)
	if err != nil {
		t.Fatal(err)
	}
	q.started = true
	q.cancel()
	if err := q.Reload(s); err == nil || !strings.Contains(err.Error(), "shutdown") {
		t.Errorf("Reload during shutdown: %v", err)
	}
	q.Close()
}

// TestCAFileThroughBuildConfig: a CA file that cannot be read fails the whole
// load, at Start and at Reload alike.
func TestCAFileThroughBuildConfig(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	pr := e.probes()
	pr.Semp.TLS.CAFile = filepath.Join(t.TempDir(), "no-such-ca.pem")
	err := e.p.Start(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr})
	if err == nil || !strings.Contains(err.Error(), "ca_file") {
		t.Errorf("error %v", err)
	}
}

// TestCAFileThroughTheInjectedReader: with Deps.LoadCA the CA file is read
// through the seam and never from the file system; a failing seam fails the
// start and names the path.
func TestCAFileThroughTheInjectedReader(t *testing.T) {
	const path = "/virtual/ca.pem"
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	pr := e.probes()
	pr.Semp.TLS.CAFile = path
	settings := Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: pr}

	e.p.d.LoadCA = func(string) ([]byte, error) { return nil, errors.New("seam read failed") }
	err := e.p.Start(settings)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "seam read failed") {
		t.Fatalf("a failing LoadCA gave %v, want an error that names the path and the cause", err)
	}

	_, pemBytes, err := fakebroker.SelfSignedCert(e.clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	var asked string
	e.p.d.LoadCA = func(p string) ([]byte, error) { asked = p; return pemBytes, nil }
	if err := e.p.Start(settings); err != nil {
		t.Fatalf("Start with a CA file served by LoadCA: %v", err)
	}
	if asked != path {
		t.Errorf("LoadCA was asked for %q, want %q", asked, path)
	}
}

// TestWatchdogWithNoRoundYet: when nothing was ever published the first mark
// is round 1 at the start time, counted from the start of the watchdog.
func TestWatchdogWithNoRoundYet(t *testing.T) {
	e := newEnv(t)
	e.manual.Store(true) // the test plays the state store, which has no round
	_, spec := e.startNode("a", "a1")
	t0 := e.clock.Now()
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	e.settle(3)
	e.clock.Advance(9 * time.Second) // (fall + 1) * interval (R28)
	s := e.sink.nextSynthetic(t)
	if s.Number != 1 || !s.Tick.Equal(t0) || len(s.Nodes) != 0 {
		t.Fatalf("first mark %+v", s)
	}
}

// TestDNSLookupTimeoutText: a lookup that blocks past semp.timeout is a WARN
// that names the timeout, and the node keeps no address.
func TestDNSLookupTimeoutText(t *testing.T) {
	e := newEnv(t)
	_, a := e.startNode("a", "a1")
	a.Host = "slow.example.internal"
	e.res.setBlock("slow.example.internal", true)
	e.startWithRefresh(time.Minute, a)
	until(t, "the lookup and request deadlines", func() bool { return e.clock.Pending() >= 5 })
	e.clock.Advance(e.probes().Semp.Timeout)
	until(t, "the WARN of the timed-out lookup", func() bool {
		return len(e.logs.lines("level=WARN", "dns lookup failed", "timed out")) >= 1
	})
}

// TestReloadRemovesANode: a node that is no longer in the settings is
// dropped at the reload and the next round carries the remaining node only.
func TestReloadRemovesANode(t *testing.T) {
	e := newEnv(t)
	_, s1 := e.startNode("a", "a1")
	_, s2 := e.startNode("a", "a2")
	e.start(model.ModeHA, nil, s1, s2)
	if r := e.sink.next(t); len(r.Nodes) != 2 {
		t.Fatalf("round 1 %+v", r.Nodes)
	}
	e.settle(3) // ticker, DNS timer, watchdog timer
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{s1}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	e.settle(3)
	r := e.tickRound(3 * time.Second)
	if r.Number != 2 || len(r.Nodes) != 1 || r.Nodes[0].Node.Name != "a1" {
		t.Errorf("round 2 %d %+v", r.Number, r.Nodes)
	}
}

// TestDuplicateNodeAndVPNInSettings: a node listed twice is asked once and a
// VPN listed twice is one name in the set.
func TestDuplicateNodeAndVPNInSettings(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec, spec)
	if r := e.sink.next(t); len(r.Nodes) != 1 {
		t.Errorf("round %+v", r.Nodes)
	}
	set := newVPNSet([]model.VPNSpec{{Name: "one"}, {Name: "two"}, {Name: "one"}})
	if len(set.order) != 2 {
		t.Errorf("names %v", set.order)
	}
}

// TestMalformedItemsCounted: the malformed entries of a P2a reply reach the
// malformed-items counter of the node.
func TestMalformedItemsCounted(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	bad := fakebroker.NewVPN("vpn one", "")
	bad.OmitLocalStatus = true
	node.Update(func(s *fakebroker.Script) { s.VPNs = []fakebroker.VPN{bad} })
	e.start(model.ModeDR, []string{"vpn one"}, spec)
	e.sink.next(t)
	if got := e.rec.Counter(model.CounterProbeMalformedItems, "a", "a1"); got != 1 {
		t.Errorf("malformed items %v, want 1", got)
	}
}

// TestStaleEndEventsAreIgnored: the end of a request of a removed node, or of
// one that is no longer the request in flight, changes nothing.
func TestStaleEndEventsAreIgnored(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	cfg, err := e.p.buildConfig(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()})
	if err != nil {
		t.Fatal(err)
	}
	r := newRunner(e.p, cfg)
	t.Cleanup(r.ticker.Stop)
	ns := r.order[0]
	r.ended(endEvent{ns: ns, kind: model.ProbeRedundancy, id: 99}) // nothing in flight
	ns.slots[0].inflight = &flight{id: 7, cancel: func(error) {}}
	r.ended(endEvent{ns: ns, kind: model.ProbeRedundancy, id: 8}) // another request
	if ns.slots[0].inflight == nil || ns.slots[0].uncounted != nil {
		t.Errorf("a stale end changed the slot: %+v", ns.slots[0])
	}
	ns.removed = true
	r.ended(endEvent{ns: ns, kind: model.ProbeRedundancy, id: 7})
	if ns.slots[0].inflight == nil {
		t.Error("the end of a removed node was handled")
	}
}

// TestSmallTypesAndErrors: the text and the cause of the typed errors.
func TestSmallTypesAndErrors(t *testing.T) {
	f := newFailure(model.ResultHTTP, "HTTP status 503")
	if got := f.Error(); got != "http: HTTP status 503" {
		t.Errorf("failure text %q", got)
	}
	te := &tlsError{err: os.ErrPermission}
	if te.Error() != os.ErrPermission.Error() || !errors.Is(te, os.ErrPermission) {
		t.Errorf("tlsError %v", te)
	}
}

// TestCAFileIsADirectory: a CA path that opens but cannot be read is an
// error that names the file.
func TestCAFileIsADirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := loadCAPool(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Errorf("error %v", err)
	}
}

// TestTLSNodeConnectRefused: a refused connection to an https node is class
// connect, not tls.
func TestTLSNodeConnectRefused(t *testing.T) {
	e := newEnv(t)
	l := testkit.Listen(t)
	addr := l.Addr().String()
	_ = l.Close()
	res := e.run(e.client(e.specFor("a", "a1", addr, model.SchemeHTTPS)), model.ProbeRedundancy)
	if res.result != model.ResultConnect {
		t.Errorf("%v %v", res.result, res.fail)
	}
}

// TestPrepareLoadsEverythingAndApplyLoadsNothing: a set that cannot be
// prepared (a credential file that cannot be read) leaves the running set in
// force and gives an error; a prepared set is applied by Apply, which reads no
// file: it keeps the set that Prepare loaded.
func TestPrepareLoadsEverythingAndApplyLoadsNothing(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec)
	e.sink.next(t)
	e.settle(3)

	bad := e.probes()
	bad.Semp.UsernameFile = filepath.Join(t.TempDir(), "gone")
	if _, err := e.p.Prepare(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: bad}); err == nil ||
		!strings.Contains(err.Error(), "the running probe set stays") {
		t.Fatalf("Prepare with an unreadable credential file = %v, want a refusal that keeps the running set", err)
	}

	next := e.probes()
	next.Semp.Timeout = 2 * time.Second
	pr, err := e.p.Prepare(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: next})
	if err != nil {
		t.Fatal(err)
	}
	e.writeCreds("rotated-user", "rotated-pass") // after Prepare: Apply keeps what Prepare read
	if err := e.p.Apply(pr); err != nil {
		t.Fatalf("Apply = %v, want nil", err)
	}
	if got := e.p.current().s.Probes.Semp.Timeout; got != 2*time.Second {
		t.Errorf("the probe set in force has timeout %v, want the applied 2s", got)
	}
	// The ticker restarted: its first request carries the credential that
	// Prepare read, which the broker takes; the rotated one it would refuse.
	if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultOK {
		t.Errorf("the first round after Apply: %+v, want an accepted request", r.Nodes[0].P1)
	}
}

// TestReloadWakesTheWatchdog: the watchdog slept for the interval that was in
// force; a reload that lowers it wakes the watchdog, which beats at once and
// sizes its next wait by the new interval.
func TestReloadWakesTheWatchdog(t *testing.T) {
	e := newEnv(t)
	_, spec := e.startNode("a", "a1")
	e.startWith(func(p *model.ProbeSpec) { p.Interval = 30 * time.Second; p.Semp.Timeout = 3 * time.Second }, spec)
	e.settle(3) // ticker, DNS timer, watchdog timer
	before := e.dog.count()
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(testkit.Wait)
	for e.dog.count() <= before {
		if time.Now().After(deadline) {
			t.Fatalf("the watchdog did not beat after the reload (%d beats)", e.dog.count())
		}
		runtime.Gosched()
	}
}
