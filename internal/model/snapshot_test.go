package model

import (
	"net/netip"
	"reflect"
	"testing"
	"time"
)

func a1() NodeID { return NodeID{Site: "site-a", Name: "a1"} }

// sampleData builds a snapshot content with every kind of record, so the
// tests can check lookup and immutability on all of them.
func sampleData() SnapshotData {
	return SnapshotData{
		Round: Round{
			Number:     12,
			Tick:       t0(),
			Published:  t0().Add(time.Second),
			ValidUntil: t0().Add(15 * time.Second),
		},
		Nodes: []NodeView{
			{
				Spec:      NodeSpec{Site: "site-a", Name: "a1", Host: "a1.example.internal"},
				Addresses: Addresses{Host: []netip.Addr{netip.MustParseAddr("192.0.2.10")}},
				Verdict:   VerdictActive,
				Readings:  []Reading{{Value: ValueUp, Current: true}},
			},
			{Spec: NodeSpec{Site: "site-a", Name: "a2"}, Verdict: VerdictNotActive},
		},
		Sites: []SiteView{{
			Name:              "site-a",
			Result:            ResolvedResult("a1"),
			Standby:           "a2",
			InconclusiveNodes: []NodeName{"a1"},
		}},
		VPNs: []VPNView{{
			Name:   "orders",
			Values: []VPNSiteValue{{Site: "site-a", Value: ValueUp, Node: "a1"}},
			Result: VPNResult{ActiveSite: "site-a"},
		}},
		Routes: []RouteView{
			{ID: RouteID{Listener: "orders-smf", Route: "default"}, Outcome: DialOutcome(a1(), t0().Add(10*time.Second), ReasonSignalLost)},
			{ID: RouteID{Listener: "tls-shared", Route: "pay"}, Outcome: RefuseOutcome(ReasonVPNNotUp)},
		},
		Checks:     []CheckView{{Check: CheckSameRole, Site: "site-a", InForce: true, Rounds: 2}},
		SempOutage: SempOutage{InForce: true, Classes: []NodeClass{{Node: a1(), Class: ResultTimeout}}},
	}
}

func TestSnapshotLookup(t *testing.T) {
	s := NewSnapshot(sampleData())

	if got := s.Round().Number; got != 12 {
		t.Errorf("Round().Number = %d, want 12", got)
	}
	if got, want := s.ValidUntil(), t0().Add(15*time.Second); !got.Equal(want) {
		t.Errorf("ValidUntil() = %v, want %v", got, want)
	}
	if s.WarmingUp() {
		t.Error("WarmingUp() = true, want false")
	}

	if n, ok := s.Node(a1()); !ok || n.Verdict != VerdictActive {
		t.Errorf("Node(a1) = %+v, %v", n, ok)
	}
	if _, ok := s.Node(NodeID{Site: "site-b", Name: "b1"}); ok {
		t.Error("Node must report false for an unknown node")
	}
	if got := len(s.Nodes()); got != 2 {
		t.Errorf("len(Nodes()) = %d, want 2", got)
	}

	if v, ok := s.Site("site-a"); !ok || v.Standby != "a2" {
		t.Errorf("Site(site-a) = %+v, %v", v, ok)
	}
	if _, ok := s.Site("site-z"); ok {
		t.Error("Site must report false for an unknown site")
	}
	if got := len(s.Sites()); got != 1 {
		t.Errorf("len(Sites()) = %d, want 1", got)
	}

	if v, ok := s.VPN("orders"); !ok || v.Result.ActiveSite != "site-a" {
		t.Errorf("VPN(orders) = %+v, %v", v, ok)
	}
	if _, ok := s.VPN("audit"); ok {
		t.Error("VPN must report false for an unknown VPN")
	}
	if got := len(s.VPNs()); got != 1 {
		t.Errorf("len(VPNs()) = %d, want 1", got)
	}

	if got := len(s.Checks()); got != 1 {
		t.Errorf("len(Checks()) = %d, want 1", got)
	}
	if o := s.SempOutage(); !o.InForce || len(o.Classes) != 1 || o.Classes[0].Class != ResultTimeout {
		t.Errorf("SempOutage() = %+v", o)
	}
}

func TestSnapshotRouteLookup(t *testing.T) {
	s := NewSnapshot(sampleData())
	if got := s.RouteCount(); got != 2 {
		t.Fatalf("RouteCount() = %d, want 2", got)
	}
	if got := len(s.Routes()); got != 2 {
		t.Errorf("len(Routes()) = %d, want 2", got)
	}
	tests := []struct {
		name   string
		idx    RouteIndex
		wantOK bool
		want   RouteID
	}{
		{"first", 0, true, RouteID{Listener: "orders-smf", Route: "default"}},
		{"second", 1, true, RouteID{Listener: "tls-shared", Route: "pay"}},
		{"past the end", 2, false, RouteID{}},
		{"negative", -1, false, RouteID{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, ok := s.Route(tt.idx)
			if ok != tt.wantOK || r.ID != tt.want {
				t.Errorf("Route(%d) = %+v, %v; want id %v, ok %v", tt.idx, r, ok, tt.want, tt.wantOK)
			}
		})
	}
	if i, ok := s.RouteIndexOf(RouteID{Listener: "tls-shared", Route: "pay"}); !ok || i != 1 {
		t.Errorf("RouteIndexOf(tls-shared/pay) = %d, %v; want 1, true", i, ok)
	}
	if _, ok := s.RouteIndexOf(RouteID{Listener: "nope", Route: "x"}); ok {
		t.Error("RouteIndexOf must report false for an unknown route")
	}
}

func TestSnapshotDuplicateIDsResolveToTheFirst(t *testing.T) {
	d := SnapshotData{
		Nodes: []NodeView{
			{Spec: NodeSpec{Site: "s", Name: "n"}, Verdict: VerdictActive},
			{Spec: NodeSpec{Site: "s", Name: "n"}, Verdict: VerdictNotActive},
		},
		Sites: []SiteView{{Name: "s", Standby: "first"}, {Name: "s", Standby: "second"}},
		VPNs:  []VPNView{{Name: "v", Absent: true}, {Name: "v"}},
		Routes: []RouteView{
			{ID: RouteID{Listener: "l", Route: "r"}, Outcome: RefuseOutcome(ReasonStarting)},
			{ID: RouteID{Listener: "l", Route: "r"}, Outcome: RefuseOutcome(ReasonNoneActive)},
		},
	}
	s := NewSnapshot(d)
	if n, _ := s.Node(NodeID{Site: "s", Name: "n"}); n.Verdict != VerdictActive {
		t.Errorf("duplicate node: got verdict %q, want the first (ACTIVE)", n.Verdict)
	}
	if v, _ := s.Site("s"); v.Standby != "first" {
		t.Errorf("duplicate site: got %q, want first", v.Standby)
	}
	if v, _ := s.VPN("v"); !v.Absent {
		t.Error("duplicate VPN: want the first entry")
	}
	if i, _ := s.RouteIndexOf(RouteID{Listener: "l", Route: "r"}); i != 0 {
		t.Errorf("duplicate route: index %d, want 0", i)
	}
}

func TestSnapshotIsImmutable(t *testing.T) {
	d := sampleData()
	s := NewSnapshot(d)
	want := NewSnapshot(sampleData())

	// Changing what the store passed in does not reach the snapshot.
	d.Nodes[0].Addresses.Host[0] = netip.MustParseAddr("198.51.100.1")
	d.Nodes[0].Readings[0].Value = ValueNone
	d.Sites[0].InconclusiveNodes[0] = "changed"
	d.VPNs[0].Values[0].Value = ValueNone
	d.Routes[0].Outcome = RefuseOutcome(ReasonStarting)
	d.Checks[0].InForce = false
	d.SempOutage.Classes[0].Class = ResultParse

	// Changing what an accessor returned does not reach it either.
	nodes := s.Nodes()
	nodes[0].Addresses.Host[0] = netip.MustParseAddr("198.51.100.2")
	nodes[0].Readings[0].Value = ValueNone
	n, _ := s.Node(a1())
	n.Addresses.Host[0] = netip.MustParseAddr("198.51.100.3")
	sites := s.Sites()
	sites[0].InconclusiveNodes[0] = "changed"
	site, _ := s.Site("site-a")
	site.InconclusiveNodes[0] = "changed"
	vpns := s.VPNs()
	vpns[0].Values[0].Value = ValueNone
	vpn, _ := s.VPN("orders")
	vpn.Values[0].Value = ValueNone
	s.Routes()[0] = RouteView{}
	s.Checks()[0].InForce = false
	s.SempOutage().Classes[0].Class = ResultParse

	if !reflect.DeepEqual(s.data, want.data) {
		t.Errorf("snapshot changed after construction:\n got %+v\nwant %+v", s.data, want.data)
	}
}

func TestInitialSnapshot(t *testing.T) {
	ids := []RouteID{
		{Listener: "orders-smf", Route: "default"},
		{Listener: "tls-shared", Route: "pay"},
	}
	s := NewInitialSnapshot(ids)
	if !s.WarmingUp() {
		t.Error("the initial snapshot must be warming up (R26)")
	}
	if !s.ValidUntil().IsZero() {
		t.Error("the initial snapshot must not set valid_until (design 4.9)")
	}
	if got := s.RouteCount(); got != 2 {
		t.Fatalf("RouteCount() = %d, want 2", got)
	}
	for i := range ids {
		r, _ := s.Route(RouteIndex(i))
		if r.ID != ids[i] || r.Outcome != RefuseOutcome(ReasonStarting) {
			t.Errorf("route %d = %+v, want Refuse(starting) for %v", i, r, ids[i])
		}
	}
	// Long after the start, with no valid_until, every route still says starting.
	// The initial routes carry no selection, and no table needs one to match.
	for _, sel := range []RouteSelection{{}, {VPN: "orders", Target: DefaultTarget()}} {
		if got := s.Decide(0, ids[0], sel, t0().Add(240*time.Hour)); got != RefuseOutcome(ReasonStarting) {
			t.Errorf("Decide(%+v) = %+v; want Refuse(starting)", sel, got)
		}
	}
	if empty := NewInitialSnapshot(nil); empty.RouteCount() != 0 {
		t.Error("an initial snapshot of no routes must be empty")
	}
}

// Design 4.7, 4.9; R24, R28: the data plane compares the outcome's deadline
// and valid_until with the clock for every connection.
func TestSnapshotDecide(t *testing.T) {
	valid := t0().Add(15 * time.Second)
	deadline := t0().Add(10 * time.Second)
	dialID := RouteID{Listener: "l", Route: "dial"}
	plainID := RouteID{Listener: "l", Route: "plain"}
	refuseID := RouteID{Listener: "l", Route: "refuse"}
	orders := RouteSelection{VPN: "orders", Target: DefaultTarget()}
	d := SnapshotData{
		Round: Round{ValidUntil: valid},
		Routes: []RouteView{
			{ID: dialID, Selects: orders, Outcome: DialOutcome(a1(), deadline, ReasonHAConflict)},
			{ID: plainID, Selects: orders, Outcome: DialOutcome(a1(), time.Time{}, "")},
			{ID: refuseID, Selects: orders, Outcome: RefuseOutcome(ReasonNoneActive)},
		},
	}
	s := NewSnapshot(d)
	unknown := RouteID{Listener: "l", Route: "added-by-a-reload"}
	tests := []struct {
		name string
		idx  RouteIndex
		id   RouteID
		now  time.Time
		want RouteOutcome
	}{
		{"dial before its deadline", 0, dialID, deadline.Add(-time.Second), d.Routes[0].Outcome},
		{"dial at its deadline: the deadline's cause", 0, dialID, deadline, RefuseOutcome(ReasonHAConflict)},
		{"dial without deadline, before valid_until", 1, plainID, valid, d.Routes[1].Outcome},
		{"at valid_until itself the snapshot is still valid", 1, plainID, valid, d.Routes[1].Outcome},
		{"after valid_until even a plain dial refuses", 1, plainID, valid.Add(time.Nanosecond), RefuseOutcome(ReasonSignalLost)},
		{"after valid_until even a refusal is signal-lost", 2, refuseID, valid.Add(time.Second), RefuseOutcome(ReasonSignalLost)},
		{"a refusal before valid_until is unchanged", 2, refuseID, valid, RefuseOutcome(ReasonNoneActive)},
		// The index and the id disagree: the id decides.
		{"stale index, route found by id", 2, dialID, deadline.Add(-time.Second), d.Routes[0].Outcome},
		{"index past the table, route found by id", 9, plainID, valid, d.Routes[1].Outcome},
		{"negative index, route found by id", -1, refuseID, valid, RefuseOutcome(ReasonNoneActive)},
		// The snapshot does not know the id: no result yet.
		{"unknown id at a valid index", 0, unknown, valid, RefuseOutcome(ReasonStarting)},
		{"unknown id at an index past the table", 7, unknown, valid, RefuseOutcome(ReasonStarting)},
		{"unknown id past valid_until: the backstop first", 0, unknown, valid.Add(time.Second), RefuseOutcome(ReasonSignalLost)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.Decide(tt.idx, tt.id, orders, tt.now); got != tt.want {
				t.Errorf("Decide(%d, %v) = %+v, want %+v", tt.idx, tt.id, got, tt.want)
			}
		})
	}
	// E52: the id is the same and what it selects is not, as when a reload
	// moves the SNI routes, which are named by position. The caller's route
	// has no result in this snapshot, whatever the outcome of the other one.
	standby := RouteSelection{VPN: "orders", Target: Target{Site: "active", Node: SelectorStandby}}
	other := []struct {
		name    string
		idx     RouteIndex
		id      RouteID
		selects RouteSelection
		now     time.Time
		want    RouteOutcome
	}{
		{"another VPN at the index", 1, plainID, RouteSelection{VPN: "billing", Target: DefaultTarget()}, valid, RefuseOutcome(ReasonStarting)},
		{"another target at the index", 1, plainID, standby, valid, RefuseOutcome(ReasonStarting)},
		{"no VPN at the index", 1, plainID, RouteSelection{Target: DefaultTarget()}, valid, RefuseOutcome(ReasonStarting)},
		{"another target, found by id", 0, plainID, standby, valid, RefuseOutcome(ReasonStarting)},
		{"a refusal of another selection", 2, refuseID, standby, valid, RefuseOutcome(ReasonStarting)},
		{"past valid_until: the backstop first", 1, plainID, standby, valid.Add(time.Nanosecond), RefuseOutcome(ReasonSignalLost)},
	}
	for _, tt := range other {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.Decide(tt.idx, tt.id, tt.selects, tt.now); got != tt.want {
				t.Errorf("Decide(%d, %v, %+v) = %+v, want %+v", tt.idx, tt.id, tt.selects, got, tt.want)
			}
		})
	}
}

func TestSnapshotNodeAddresses(t *testing.T) {
	s := NewSnapshot(sampleData())
	want := netip.MustParseAddr("192.0.2.10")
	got, spec, ok := s.NodeAddresses(a1())
	if !ok || len(got.Host) != 1 || got.Host[0] != want {
		t.Fatalf("NodeAddresses(a1) = %+v, %v", got, ok)
	}
	if spec != sampleData().Nodes[0].Spec {
		t.Errorf("NodeAddresses(a1) gives the node %+v, want the one the addresses belong to", spec)
	}
	got.Host[0] = netip.MustParseAddr("198.51.100.9")
	if again, _, _ := s.NodeAddresses(a1()); again.Host[0] != want {
		t.Error("NodeAddresses must return a copy")
	}
	if _, _, ok := s.NodeAddresses(NodeID{Site: "site-z", Name: "z1"}); ok {
		t.Error("NodeAddresses must report false for an unknown node")
	}
}
