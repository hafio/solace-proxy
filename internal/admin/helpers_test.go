package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

type fakeStatus struct{ h model.StatusHeader }

func (f *fakeStatus) StatusHeader() model.StatusHeader { return f.h }

type fakeListeners struct {
	ls    []model.ListenerStatus
	calls int
	// hook, when set, runs inside each call with its number (1 for the first).
	hook func(call int)
}

func (f *fakeListeners) ListenerStatuses() []model.ListenerStatus {
	f.calls++
	if f.hook != nil {
		f.hook(f.calls)
	}
	return f.ls
}

type fakeHeartbeats struct{ hbs []model.Heartbeat }

func (f *fakeHeartbeats) Heartbeats() []model.Heartbeat { return f.hbs }

type fakeReady struct{ r model.Readiness }

func (f *fakeReady) Readiness() model.Readiness { return f.r }

// rig is an endpoint on fakes.
type rig struct {
	clock    *testkit.FakeClock
	snaps    *testkit.SnapshotHolder
	status   *fakeStatus
	ls       *fakeListeners
	hbs      *fakeHeartbeats
	ready    *fakeReady
	logs     *syncBuf
	interval time.Duration
	srv      *Server
	deps     Deps
}

const fakeMetricsBody = "# fake metrics\n"

func newRig(t *testing.T, mods ...func(*Deps)) *rig {
	t.Helper()
	r := &rig{}
	r.clock = testkit.NewFakeClock(time.Time{})
	r.snaps = testkit.NewSnapshotHolder(nil)
	r.ls = &fakeListeners{}
	r.hbs = &fakeHeartbeats{}
	r.ready = &fakeReady{r: model.Readiness{ListenersBound: true}}
	r.logs = &syncBuf{}
	r.interval = 2 * time.Second
	r.status = &fakeStatus{}
	r.status.h.Build = model.BuildInfo{Version: "dev", Commit: "none"}
	r.status.h.Instance = "host-1"
	r.status.h.Mode = model.ModeHA
	r.status.h.Group = "g"
	r.status.h.Readiness = model.Readiness{ListenersBound: true}
	r.status.h.ConfigHash = "abc"
	var d Deps
	d.Snapshots, d.Status, d.Listeners, d.Heartbeats, d.Readiness = r.snaps, r.status, r.ls, r.hbs, r.ready
	d.Metrics = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(fakeMetricsBody))
	})
	d.Clock = r.clock
	d.Interval = func() time.Duration { return r.interval }
	d.Logger = slog.New(slog.NewTextHandler(r.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	for _, m := range mods {
		m(&d)
	}
	r.deps = d
	srv, err := New(d)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.srv = srv
	return r
}

func (r *rig) do(method, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.srv.Handler().ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

func (r *rig) get(target string) *httptest.ResponseRecorder { return r.do(http.MethodGet, target) }

func decode(t *testing.T, body string) any {
	t.Helper()
	var doc any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, body)
	}
	return doc
}

// at walks a decoded JSON document along a dotted path; a missing key or a
// bad index gives nil.
func at(doc any, path string) any {
	cur := doc
	for _, p := range strings.Split(path, ".") {
		switch c := cur.(type) {
		case map[string]any:
			cur = c[p]
		case []any:
			i, err := strconv.Atoi(p)
			if err != nil || i < 0 || i >= len(c) {
				return nil
			}
			cur = c[i]
		default:
			return nil
		}
	}
	return cur
}

// expect checks path/value pairs (the value as fmt.Sprint prints it; nil
// prints <nil>).
func expect(t *testing.T, doc any, pairs [][2]string) {
	t.Helper()
	for _, p := range pairs {
		if got := fmt.Sprint(at(doc, p[0])); got != p[1] {
			t.Errorf("%s = %q, want %q", p[0], got, p[1])
		}
	}
}

func addr(s string) netip.Addr { return netip.MustParseAddr(s) }

func nodeID(site, name string) model.NodeID {
	return model.NodeID{Site: model.SiteName(site), Name: model.NodeName(name)}
}

func routeID(listener, route string) model.RouteID {
	return model.RouteID{Listener: model.ListenerName(listener), Route: model.RouteName(route)}
}

// fullSnapshot fills every field of design 9 that /status shows: a dr group
// with a held site, a site in a conflict episode, a conflict-held VPN with
// its episode and slots, a node with both requests and readings, a node
// without a P2a and a mate it cannot read.
func fullSnapshot(now time.Time) *model.Snapshot {
	sec := func(n int) time.Time { return now.Add(time.Duration(n) * time.Second) }

	var n1 model.NodeView
	n1.Spec = model.NodeSpec{Site: "a", Name: "n1", Host: "a1.example.net", ProbeHost: "a1-mgmt.example.net", SempScheme: model.SchemeHTTPS, SempPort: 943}
	n1.Addresses = model.Addresses{Host: []netip.Addr{addr("192.0.2.1")}, ProbeHost: []netip.Addr{addr("192.0.2.101")}, LastGood: sec(-30)}
	n1.Addresses.LastError = "lookup failed \"x\"\n</script>"
	n1.Verdict, n1.Suspect = model.VerdictActive, true
	n1.Sample = model.NodeSample{Sample: model.SampleU, Detail: model.ResultTimeout}
	n1.Mate = model.MateView{Known: true, Active: true, RouterName: "b-router"}
	n1.BackoffUntil = sec(90)
	n1.P1 = model.P1Outcome{Result: model.ResultOK, Duration: 120 * time.Millisecond, End: sec(-4), Role: "Primary", PrimaryActivity: "Local Active", BackupActivity: "Shutdown"}
	n1.HasP2a = true
	n1.P2a = model.P2aOutcome{Result: model.ResultOK, Duration: 1500 * time.Millisecond, End: sec(-3)}
	var r1, r2 model.Reading
	r1.VPNEntry = model.VPNEntry{VPN: "my vpn", Kind: model.ReadingText, LocalStatus: "Up", Enabled: "true", Operational: "true", LocallyConfigured: "true"}
	r1.Value, r1.Current, r1.LastCurrent, r1.KeptUntil = model.ValueUp, true, sec(-3), sec(40)
	r2.VPNEntry = model.VPNEntry{VPN: "v2", Kind: model.ReadingText, LocalStatus: "Down", DownReason: "link down"}
	r2.Value, r2.LastCurrent = model.ValueNotUp, sec(-70)
	n1.Readings = []model.Reading{r1, r2}

	var b1 model.NodeView
	b1.Spec = model.NodeSpec{Site: "b", Name: "n1", Host: "b1.example.net", SempScheme: model.SchemeHTTPS, SempPort: 943}
	b1.Verdict = model.VerdictNotActive
	b1.Sample = model.NodeSample{Sample: model.SampleN}
	b1.P1 = model.P1Outcome{Result: model.ResultBackoff}

	var sa, sb, sc model.SiteView
	sa.Name, sa.Standby = "a", "n2"
	sa.Result = model.HeldResult("n1", sec(20), model.ReasonSignalLost)
	sa.Episode.Episode = model.Episode{Open: true, Opened: sec(-100), Deadline: sec(50)}
	sa.Episode.HeldNode = "n1"
	sb.Name, sb.Result = "b", model.UnresolvedResult(model.ReasonNoneActive)
	sc.Name, sc.Result = "c", model.HeldResult("n1", sec(10), model.ReasonHAConflict)

	var v1, v2 model.VPNView
	v1.Name = "my vpn"
	v1.Values = []model.VPNSiteValue{{Site: "a", Value: model.ValueUp, Node: "n1", Kept: true, KeptUntil: sec(40)}, {Site: "b", Value: model.ValueNone}}
	v1.Result = model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: sec(30), Detail: "held"}
	v1.Episode.Episode = model.Episode{Open: true, Opened: sec(-60), Deadline: sec(30)}
	v1.Episode.HeldActive, v1.Episode.HeldStandby = "a", "b"
	v1.Absent = true
	v1.Slots[model.SlotActiveActive] = model.DialOutcome(nodeID("a", "n1"), sec(30), model.ReasonDRConflict).WithHold()
	v1.Slots[model.SlotActiveStandby] = model.RefuseOutcome(model.ReasonStandbyUnavailable).WithDetail("no standby")
	v1.Slots[model.SlotStandbyActive] = model.DialOutcome(nodeID("b", "n1"), time.Time{}, "")
	v1.Slots[model.SlotStandbyStandby] = model.RefuseOutcome(model.ReasonNoneActive)
	v2.Name, v2.PinnedSite = "v2", "a"
	v2.Values = []model.VPNSiteValue{{Site: "b", Value: model.ValueStandby, Node: "n1"}}
	v2.Result = model.VPNResult{Reason: model.ReasonVPNNotUp, Detail: "x"}

	var d model.SnapshotData
	d.Round = model.Round{Number: 42, Tick: sec(-5), Synthetic: true, Published: sec(-4), ValidUntil: sec(8)}
	d.Nodes = []model.NodeView{n1, b1}
	d.Sites = []model.SiteView{sa, sb, sc}
	d.VPNs = []model.VPNView{v1, v2}
	d.Routes = []model.RouteView{{ID: routeID("main", "default")}, {ID: routeID("main", "sni-x")}, {ID: routeID("plain", "default")}}
	d.SempOutage = model.SempOutage{InForce: true, Classes: []model.NodeClass{{Node: nodeID("a", "n1"), Class: model.ResultTimeout}}}
	return model.NewSnapshot(d)
}

// fullListeners are the listener statuses that go with fullSnapshot.
func fullListeners(now time.Time) []model.ListenerStatus {
	var main, plain model.ListenerStatus
	main.Name, main.Bind, main.Protocol = "main", "0.0.0.0:55443", model.ProtocolTCPS
	main.SourceMode, main.Topology, main.Open = model.SourceClient, model.TopologyMultiActive, 12
	var r1, r2, r3 model.RouteStatus
	r1.ID = routeID("main", "default")
	r1.Outcome = model.DialOutcome(nodeID("a", "n1"), now.Add(20*time.Second), model.ReasonHAConflict).WithHold()
	r1.Counters = model.RouteCounters{Connections: 5, Refused: 2, TargetChanges: 1}
	r2.ID = routeID("main", "sni-x")
	r2.Outcome = model.RefuseOutcome(model.ReasonVPNNotUp).WithDetail("d")
	main.Routes = []model.RouteStatus{r1, r2}
	plain.Name, plain.Bind, plain.Protocol, plain.SourceMode = "plain", "0.0.0.0:55555", model.ProtocolTCP, model.SourceProxy
	r3.ID = routeID("plain", "default")
	r3.Outcome = model.DialOutcome(nodeID("a", "n1"), time.Time{}, "")
	plain.Routes = []model.RouteStatus{r3}
	return []model.ListenerStatus{main, plain}
}
