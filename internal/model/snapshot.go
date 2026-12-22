package model

import (
	"slices"
	"time"
)

// SnapshotData is the content of a Snapshot, as the state store builds it
// each round (design 4.9). NewSnapshot copies it; the store may reuse or
// change its own slices afterwards.
type SnapshotData struct {
	Round Round
	// WarmingUp is true during warm-up (R26, design 4.5): /status shows it and
	// /readyz turns ready when it ends.
	WarmingUp bool
	Nodes     []NodeView
	Sites     []SiteView
	VPNs      []VPNView
	// Routes is the route table in index order: the outcome of RouteIndex i
	// is Routes[i] (design 4.9).
	Routes     []RouteView
	Checks     []CheckView
	SempOutage SempOutage
}

// Snapshot is the immutable result of the state store for the connection
// path and the admin endpoint (design 4.9). It has no method that changes
// it: the data is copied in at construction and every accessor returns a
// copy, so a published snapshot is never changed and the next one replaces
// it whole.
type Snapshot struct {
	data     SnapshotData
	routeIdx map[RouteID]RouteIndex
	nodeIdx  map[NodeID]int
	siteIdx  map[SiteName]int
	vpnIdx   map[VPNName]int
}

// NewSnapshot builds a snapshot from data, copying every slice. A duplicate
// node, site, VPN or route id resolves to the first entry.
func NewSnapshot(d SnapshotData) *Snapshot {
	s := &Snapshot{
		routeIdx: make(map[RouteID]RouteIndex, len(d.Routes)),
		nodeIdx:  make(map[NodeID]int, len(d.Nodes)),
		siteIdx:  make(map[SiteName]int, len(d.Sites)),
		vpnIdx:   make(map[VPNName]int, len(d.VPNs)),
	}
	s.data.Round = d.Round
	s.data.WarmingUp = d.WarmingUp
	s.data.SempOutage = SempOutage{
		InForce: d.SempOutage.InForce,
		Classes: slices.Clone(d.SempOutage.Classes),
	}
	s.data.Routes = slices.Clone(d.Routes)
	s.data.Checks = slices.Clone(d.Checks)
	for _, n := range d.Nodes {
		s.data.Nodes = append(s.data.Nodes, n.clone())
	}
	for _, v := range d.Sites {
		s.data.Sites = append(s.data.Sites, v.clone())
	}
	for _, v := range d.VPNs {
		s.data.VPNs = append(s.data.VPNs, v.clone())
	}
	for i, n := range s.data.Nodes {
		if _, dup := s.nodeIdx[n.ID()]; !dup {
			s.nodeIdx[n.ID()] = i
		}
	}
	for i, v := range s.data.Sites {
		if _, dup := s.siteIdx[v.Name]; !dup {
			s.siteIdx[v.Name] = i
		}
	}
	for i, v := range s.data.VPNs {
		if _, dup := s.vpnIdx[v.Name]; !dup {
			s.vpnIdx[v.Name] = i
		}
	}
	for i, r := range s.data.Routes {
		if _, dup := s.routeIdx[r.ID]; !dup {
			s.routeIdx[r.ID] = RouteIndex(i)
		}
	}
	return s
}

// NewInitialSnapshot builds the snapshot published before the first round:
// every route is Refuse(starting), the group is warming up and ValidUntil is
// not set, so it is not checked (design 4.9, R26). The routes carry no
// selection: Decide refuses one that does not match with the same reason.
func NewInitialSnapshot(routes []RouteID) *Snapshot {
	views := make([]RouteView, len(routes))
	for i, id := range routes {
		views[i] = RouteView{ID: id, Outcome: RefuseOutcome(ReasonStarting)}
	}
	return NewSnapshot(SnapshotData{WarmingUp: true, Routes: views})
}

// Round returns the round the snapshot rests on.
func (s *Snapshot) Round() Round { return s.data.Round }

// ValidUntil returns the validity backstop (R28); the zero time means it is
// not set and must not be checked.
func (s *Snapshot) ValidUntil() time.Time { return s.data.Round.ValidUntil }

// WarmingUp reports whether the group is in warm-up (R26).
func (s *Snapshot) WarmingUp() bool { return s.data.WarmingUp }

// Nodes returns a copy of every node view, in the order they were given.
func (s *Snapshot) Nodes() []NodeView {
	out := make([]NodeView, len(s.data.Nodes))
	for i, n := range s.data.Nodes {
		out[i] = n.clone()
	}
	return out
}

// Node returns the view of one node.
func (s *Snapshot) Node(id NodeID) (NodeView, bool) {
	i, ok := s.nodeIdx[id]
	if !ok {
		return NodeView{}, false
	}
	return s.data.Nodes[i].clone(), true
}

// Sites returns a copy of every site view.
func (s *Snapshot) Sites() []SiteView {
	out := make([]SiteView, len(s.data.Sites))
	for i, v := range s.data.Sites {
		out[i] = v.clone()
	}
	return out
}

// Site returns the view of one site.
func (s *Snapshot) Site(name SiteName) (SiteView, bool) {
	i, ok := s.siteIdx[name]
	if !ok {
		return SiteView{}, false
	}
	return s.data.Sites[i].clone(), true
}

// VPNs returns a copy of every VPN view.
func (s *Snapshot) VPNs() []VPNView {
	out := make([]VPNView, len(s.data.VPNs))
	for i, v := range s.data.VPNs {
		out[i] = v.clone()
	}
	return out
}

// VPN returns the view of one VPN.
func (s *Snapshot) VPN(name VPNName) (VPNView, bool) {
	i, ok := s.vpnIdx[name]
	if !ok {
		return VPNView{}, false
	}
	return s.data.VPNs[i].clone(), true
}

// Checks returns a copy of the consistency check states.
func (s *Snapshot) Checks() []CheckView { return slices.Clone(s.data.Checks) }

// SempOutage returns the SEMP outage condition.
func (s *Snapshot) SempOutage() SempOutage {
	o := s.data.SempOutage
	o.Classes = slices.Clone(o.Classes)
	return o
}

// RouteCount returns the number of routes.
func (s *Snapshot) RouteCount() int { return len(s.data.Routes) }

// Routes returns a copy of the route table, in index order.
func (s *Snapshot) Routes() []RouteView { return slices.Clone(s.data.Routes) }

// Route returns the route at an index of the route table.
func (s *Snapshot) Route(i RouteIndex) (RouteView, bool) {
	if i < 0 || int(i) >= len(s.data.Routes) {
		return RouteView{}, false
	}
	return s.data.Routes[i], true
}

// RouteIndexOf returns the index of a route by its id.
func (s *Snapshot) RouteIndexOf(id RouteID) (RouteIndex, bool) {
	i, ok := s.routeIdx[id]
	return i, ok
}

// NodeAddresses returns a copy of the cached addresses of one node and the
// configured node they belong to, both from one entry, so that the caller can
// tell whether the snapshot's node is the one it knows (E52). The dial path
// uses it instead of Node, which would copy the whole node view.
func (s *Snapshot) NodeAddresses(id NodeID) (Addresses, NodeSpec, bool) {
	i, ok := s.nodeIdx[id]
	if !ok {
		return Addresses{}, NodeSpec{}, false
	}
	return s.data.Nodes[i].Addresses.clone(), s.data.Nodes[i].Spec, true
}

// Decide returns the outcome in force for a new connection on the route with
// the given id, decided at now (design 4.7, 4.9; R24, R28). i is the index
// the caller's route table gives the route and selects what that table says
// the route selects. The table and the snapshot can be of two configurations
// around a reload commit (design 7): a connection keeps the table it loaded
// at the accept through its SNI peek, and the tables are swapped before the
// state store publishes. So the index is trusted only when the route at i
// carries id; otherwise the route is found by id (RouteIndexOf). A snapshot
// that does not know id at all, or knows it as a route that selects something
// else, gives Refuse(starting): the caller's route has no result here (E52).
//
// Past ValidUntil (when it is set) every route is Refuse(signal-lost); this
// rule comes first, whatever the route. Otherwise the route's own outcome
// applies, with a Dial past its deadline turned into a Refuse with the
// deadline's cause (RouteOutcome.At).
//
// Boundary rules, side by side: the snapshot is past valid_until only strictly
// after it (R28); a Dial is refused from its deadline itself (R14, R30 point 3).
func (s *Snapshot) Decide(i RouteIndex, id RouteID, selects RouteSelection, now time.Time) RouteOutcome {
	if v := s.data.Round.ValidUntil; !v.IsZero() && now.After(v) {
		return RefuseOutcome(ReasonSignalLost)
	}
	r, ok := s.Route(i)
	if !ok || r.ID != id {
		idx, known := s.routeIdx[id]
		if !known {
			return RefuseOutcome(ReasonStarting)
		}
		r = s.data.Routes[idx]
	}
	if r.Selects != selects {
		return RefuseOutcome(ReasonStarting)
	}
	return r.Outcome.At(now)
}
