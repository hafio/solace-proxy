package proxy

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// RouteRef names one route of the route table: its index in the order of
// model.RouteIDs, its id and what it selects. They are the arguments of
// Snapshot.Decide, so the connection path finds its outcome without a map
// access (design 4.9, 5: a selector is only an index into existing state) and
// takes it only from a snapshot in which the id means the same (E52).
type RouteRef struct {
	Index   model.RouteIndex
	ID      model.RouteID
	Selects model.RouteSelection
}

// RouteDecision is where a route table sends one connection.
type RouteDecision struct {
	// Route is the route to take. It is valid only when Reject is empty.
	Route RouteRef

	// Reject is the reason to reset the client with; empty means the
	// connection goes on with Route. A timeout is peek-timeout here: the
	// caller, which knows whether its handshake deadline was the earlier one,
	// counts handshake-timeout instead in that case.
	Reject model.RejectReason

	// Result is the `result` label of sni_peek_total (design 9, E51). It is
	// empty on a listener without SNI, where nothing is peeked or counted. It
	// names what the peek found, whatever the policy then does: a hello
	// without SNI that the `default` policy routes is still no-sni.
	Result model.SNIPeekResult
}

// Routed reports whether the decision names a route.
func (d RouteDecision) Routed() bool { return d.Reject == "" }

// RouteTable is the route table of one listener, which is one bind address
// (design 6.3, 7): either a single route, or the exact and wildcard SNI
// maps with the two policies and the default route. It is immutable once
// built; a reload builds a new one.
type RouteTable struct {
	listener model.ListenerName
	bind     string

	// spec holds the listener settings the accept path reads per connection
	// (see listenerSettings in handle.go); it is a copy, like everything else
	// in the table.
	spec model.ListenerSpec

	// routes are the listener's routes in table order, the SNI default last.
	routes []RouteRef

	// sni is false on a listener without an `sni` block; single is then its
	// one route and the fields below are unused.
	sni    bool
	single RouteRef

	peekTimeout time.Duration

	// exact maps a lower-case host to its route.
	exact map[string]RouteRef

	// wildcard maps the part after "*." of a wildcard host to its route.
	wildcard map[string]RouteRef

	// noSNI and unknownSNI are the two policies, already resolved to the
	// decision they give.
	noSNI      RouteDecision
	unknownSNI RouteDecision
}

// Listener returns the name of the table's listener.
func (t *RouteTable) Listener() model.ListenerName { return t.listener }

// Bind returns the bind address of the table's listener.
func (t *RouteTable) Bind() string { return t.bind }

// SNI reports whether the listener routes by SNI: the connection path then
// takes a peek slot, runs Peek and hands the result to Decide.
func (t *RouteTable) SNI() bool { return t.sni }

// PeekTimeout returns the listener's `sni.peek_timeout`; 0 on a listener
// without SNI.
func (t *RouteTable) PeekTimeout() time.Duration { return t.peekTimeout }

// Routes returns a copy of the listener's routes in table order: its single
// route, or its SNI routes followed by the SNI default when one is set.
func (t *RouteTable) Routes() []RouteRef {
	return append([]RouteRef(nil), t.routes...)
}

// Decide returns the route of a connection (design 6.3). On a listener
// without SNI it is the single route and p is not looked at. On an SNI
// listener a server name is looked up, exact match first and then the
// wildcard table; a hello without a name follows the `no_sni` policy, an
// unknown name the `unknown_sni` policy, and everything else is rejected.
func (t *RouteTable) Decide(p PeekResult) RouteDecision {
	if !t.sni {
		return RouteDecision{Route: t.single}
	}
	switch p.Kind {
	case HelloSNI:
		if ref, ok := t.routeForSNI(p.ServerName); ok {
			return RouteDecision{Route: ref, Result: model.PeekMatched}
		}
		return t.unknownSNI
	case HelloNoSNI:
		return t.noSNI
	case HelloTimeout:
		return RouteDecision{Reject: model.RejectPeekTimeout, Result: model.PeekTimeout}
	default:
		return RouteDecision{Reject: model.RejectNotTLS, Result: model.PeekNotTLS}
	}
}

// routeForSNI looks a server name up: exact match on the lower-cased name,
// then the wildcard table, where "*.example.com" matches exactly one extra
// label (design 6.3). The extra label must be a DNS label, so a "*", a
// space, a control or non-ASCII byte or an oversized run in its place does
// not select the wildcard route. The name is client input and is used only
// as a map key.
func (t *RouteTable) routeForSNI(name string) (RouteRef, bool) {
	name = sniLower(name)
	if ref, ok := t.exact[name]; ok {
		return ref, true
	}
	label, rest, found := strings.Cut(name, ".")
	if !found || rest == "" || !sniIsLabel(label) {
		return RouteRef{}, false
	}
	ref, ok := t.wildcard[rest]
	return ref, ok
}

// sniIsLabel reports whether a lower-cased label is a DNS label: 1 to 63
// bytes of a-z, 0-9 and "-", neither first nor last a "-". It is the shape
// of the labels the configured hosts have (design 3).
func sniIsLabel(label string) bool {
	if len(label) < 1 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

// sniLower lower-cases the ASCII letters of a host name and nothing else.
// DNS names compare without case in ASCII only (RFC 4343); a Unicode
// lower-casing would fold other letters onto ASCII ones and rewrite invalid
// UTF-8, and so match names that are not the configured one.
func sniLower(name string) string {
	for i := 0; i < len(name); i++ {
		if name[i] < 'A' || name[i] > 'Z' {
			continue
		}
		b := []byte(name)
		for j := i; j < len(b); j++ {
			if b[j] >= 'A' && b[j] <= 'Z' {
				b[j] += 'a' - 'A'
			}
		}
		return string(b)
	}
	return name
}

// newRouteTable builds the table of one listener. refs are the listener's
// routes in the order of model.RouteIDs: l.Routes in order, then the SNI
// default when one is set.
//
// The settings were validated at load (design 3); the checks here are the
// ones the table itself rests on, and each is a fault of the whole
// configuration, so the build fails instead of dropping a route.
func newRouteTable(l model.ListenerSpec, refs []RouteRef) (*RouteTable, error) {
	t := &RouteTable{listener: l.Name, bind: l.Bind, spec: listenerSettings(l), routes: refs}
	if l.SNI == nil {
		if len(l.Routes) != 1 {
			return nil, fmt.Errorf("route table: listener %q (bind %q) has no sni block and %d routes: "+
				"a listener without sni has exactly one route; give it one route, or an sni block",
				l.Name, l.Bind, len(l.Routes))
		}
		t.single = refs[0]
		return t, nil
	}

	t.sni = true
	t.peekTimeout = l.SNI.PeekTimeout
	if t.peekTimeout <= 0 {
		return nil, fmt.Errorf("route table: listener %q (bind %q) has sni.peek_timeout %v: "+
			"every peek would time out at once; set it to 1s or more",
			l.Name, l.Bind, l.SNI.PeekTimeout)
	}
	t.exact = make(map[string]RouteRef, len(l.Routes))
	t.wildcard = make(map[string]RouteRef)
	seen := make(map[string]model.RouteName, len(l.Routes))
	for i, r := range l.Routes {
		host := sniLower(r.Host)
		if host == "" {
			return nil, fmt.Errorf("route table: listener %q (bind %q), sni route %q has no host: "+
				"no server name could select it; set its host",
				l.Name, l.Bind, r.Name)
		}
		// The maps rest on this shape: a "*" is the whole first label of a
		// wildcard host and occurs nowhere else.
		suffix, wild := strings.CutPrefix(host, "*.")
		if strings.Contains(suffix, "*") || (wild && suffix == "") {
			return nil, fmt.Errorf("route table: listener %q (bind %q), sni route %q has host %q: "+
				"a wildcard is one leading \"*.\" in front of a name; write the host as a name, or as \"*.\" and a name",
				l.Name, l.Bind, r.Name, host)
		}
		if first, dup := seen[host]; dup {
			return nil, fmt.Errorf("route table: listener %q (bind %q), sni routes %q and %q both have host %q: "+
				"a server name selects one route; remove or rename one of them",
				l.Name, l.Bind, first, r.Name, host)
		}
		seen[host] = r.Name
		if wild {
			t.wildcard[suffix] = refs[i]
		} else {
			t.exact[host] = refs[i]
		}
	}

	var def *RouteRef
	if l.SNI.Default != nil {
		def = &refs[len(l.Routes)]
	}
	var err error
	t.noSNI, err = sniPolicyDecision(l, "no_sni", l.SNI.NoSNI, def,
		model.RejectNoSNI, model.PeekNoSNI)
	if err != nil {
		return nil, err
	}
	t.unknownSNI, err = sniPolicyDecision(l, "unknown_sni", l.SNI.UnknownSNI, def,
		model.RejectUnknownSNI, model.PeekUnknownSNI)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// sniPolicyDecision resolves one policy (`no_sni` or `unknown_sni`) to the
// decision it gives: a reset with the reason, or the default route (design
// 3: the value `default` needs `sni.default`).
func sniPolicyDecision(l model.ListenerSpec, key string, action model.SNIAction, def *RouteRef,
	reject model.RejectReason, result model.SNIPeekResult) (RouteDecision, error) {
	switch action {
	case model.SNIReject:
		return RouteDecision{Reject: reject, Result: result}, nil
	case model.SNIDefault:
		if def == nil {
			return RouteDecision{}, fmt.Errorf("route table: listener %q (bind %q) has sni.%s %q and no sni.default: "+
				"the policy has no route to send the connection to; set sni.default, or the policy to %q",
				l.Name, l.Bind, key, action, model.SNIReject)
		}
		return RouteDecision{Route: *def, Result: result}, nil
	default:
		return RouteDecision{}, fmt.Errorf("route table: listener %q (bind %q) has sni.%s %q: "+
			"not a policy; set it to %q or %q",
			l.Name, l.Bind, key, action, model.SNIReject, model.SNIDefault)
	}
}

// RouteTables is the set of route tables of one configuration, one per bind
// address, with the route indexes of model.RouteIDs over all listeners. It is
// immutable once built.
type RouteTables struct {
	// order holds the tables in config order.
	order []*RouteTable

	// settings is the rest of the configuration in force for the accept path
	// (WithSettings in handle.go), so that config and route tables are
	// published as one atomic pointer (design 7 step 3).
	settings Settings

	// nodes are the configured nodes of the set's configuration. A Dial is
	// taken only when the snapshot describes its node the same way (E52).
	nodes map[model.NodeID]model.NodeSpec

	byBind map[string]*RouteTable
}

// NewRouteTables builds the route tables of a configuration. The route
// indexes follow model.RouteIDs(listeners), the one definition of the
// route-table order that the state store uses too (design 11, E52), so an
// index of these tables finds its route in a snapshot. nodes are the
// configured nodes of the same configuration: a route is dialled only at a
// node that the snapshot describes the same way (E52). Nothing of listeners
// or nodes is kept: a later change to them does not reach the tables.
func NewRouteTables(listeners []model.ListenerSpec, nodes []model.NodeSpec) (*RouteTables, error) {
	set := &RouteTables{
		order:  make([]*RouteTable, 0, len(listeners)),
		byBind: make(map[string]*RouteTable, len(listeners)),
		nodes:  make(map[model.NodeID]model.NodeSpec, len(nodes)),
	}
	for _, n := range nodes {
		set.nodes[n.ID()] = n
	}
	next := 0
	for i := range listeners {
		l := listeners[i]
		// RouteIDs over this one listener is its slice of the whole table.
		ids := model.RouteIDs(listeners[i : i+1])
		specs := model.RouteSpecs(listeners[i : i+1])
		refs := make([]RouteRef, len(ids))
		for j, id := range ids {
			refs[j] = RouteRef{Index: model.RouteIndex(next + j), ID: id, Selects: specs[j].Selection()}
		}
		next += len(ids)
		t, err := newRouteTable(l, refs)
		if err != nil {
			return nil, err
		}
		if first, dup := set.byBind[l.Bind]; dup {
			return nil, fmt.Errorf("route table: listeners %q and %q both bind %q: "+
				"a bind address is one socket with one route table; give each listener its own bind",
				first.listener, l.Name, l.Bind)
		}
		set.byBind[l.Bind] = t
		set.order = append(set.order, t)
	}
	return set, nil
}

// decide returns what a connection on the route gets from snap at now, and for
// a Dial the addresses of its node. On top of Snapshot.Decide, a Dial of a
// node that the set does not know, or that snap describes otherwise, is
// Refuse(starting): the addresses would be of one configuration and the
// backend port of the other (E52). A nil snap is Refuse(starting) too.
func (s *RouteTables) decide(snap *model.Snapshot, ref RouteRef,
	now time.Time) (model.RouteOutcome, model.Addresses) {
	starting := model.RefuseOutcome(model.ReasonStarting)
	out := starting
	if snap != nil {
		out = snap.Decide(ref.Index, ref.ID, ref.Selects, now)
	}
	if !out.IsDial() {
		return out, model.Addresses{}
	}
	addrs, have, _ := snap.NodeAddresses(out.Node)
	if want, known := s.nodes[out.Node]; !known || want != have {
		return starting, model.Addresses{}
	}
	return out, addrs
}

// ForBind returns the table of the listener on a bind address, written as
// the listener's `bind` has it.
func (s *RouteTables) ForBind(bind string) (*RouteTable, bool) {
	t, ok := s.byBind[bind]
	return t, ok
}

// Tables returns the tables in config order.
func (s *RouteTables) Tables() []*RouteTable {
	return append([]*RouteTable(nil), s.order...)
}

// RouteTableStore publishes the route tables in force through one atomic
// pointer (design 7 step 3). A reload builds the whole new set first and
// swaps it in one step, so a connection sees the old tables or the new ones
// and never a half-built table or a mix of two configurations; it loads the
// pointer once and keeps what it got.
type RouteTableStore struct {
	p atomic.Pointer[RouteTables]
}

// NewRouteTableStore returns a store that publishes first. A nil first is an
// empty set, so Load never returns nil.
func NewRouteTableStore(first *RouteTables) *RouteTableStore {
	s := &RouteTableStore{}
	s.p.Store(routeTablesOrEmpty(first))
	return s
}

// Load returns the tables in force. It never returns nil.
func (s *RouteTableStore) Load() *RouteTables { return s.p.Load() }

// Swap publishes next and returns the set it replaced. A nil next is an
// empty set.
func (s *RouteTableStore) Swap(next *RouteTables) *RouteTables {
	return s.p.Swap(routeTablesOrEmpty(next))
}

// routeTablesOrEmpty turns nil into a set without tables.
func routeTablesOrEmpty(s *RouteTables) *RouteTables {
	if s != nil {
		return s
	}
	return &RouteTables{byBind: map[string]*RouteTable{}}
}
