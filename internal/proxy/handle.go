package proxy

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// Settings is the part of the configuration in force that the accept path
// reads per connection besides the route tables. It travels with the route
// tables (RouteTables.WithSettings), so config and route tables are
// published as one atomic pointer and a connection never mixes two
// configurations (design 7 step 3). The values were validated at load
// (design 3). The zero value admits nothing: a global cap of 0, no peek or
// dial slot and a handshake deadline that has passed already.
type Settings struct {
	// Limits is the `limits` block: the caps, the slots and the timeouts.
	Limits model.LimitsSpec
	// Keepalive is the `keepalive` block, for both legs.
	Keepalive model.KeepaliveSpec
	// LogConnections is `log.connections` (design 9).
	LogConnections model.LogConnections
	// Topology is `transparent.topology`, shown in the listener status (E47).
	Topology model.Topology
}

// WithSettings returns a copy of the set that carries st. The tables are
// shared: they are immutable.
func (s *RouteTables) WithSettings(st Settings) *RouteTables {
	c := *s
	c.settings = st
	return &c
}

// Settings returns the settings the set carries.
func (s *RouteTables) Settings() Settings { return s.settings }

// listenerSettings copies what the accept path reads of a listener per
// connection: the name, the bind address, the protocol, the backend ports,
// the cap, the allow-list and the source mode. The SNI block and the routes
// are in the table itself.
func listenerSettings(l model.ListenerSpec) model.ListenerSpec {
	return model.ListenerSpec{
		Name:           l.Name,
		Bind:           l.Bind,
		Protocol:       l.Protocol,
		BackendPort:    l.BackendPort,
		PortOverride:   maps.Clone(l.PortOverride),
		MaxConnections: l.MaxConnections,
		AllowSources:   slices.Clone(l.AllowSources),
		SourceMode:     l.SourceMode,
	}
}

// HandlerOptions are the dependencies of a Handler.
type HandlerOptions struct {
	// Clock gives the handshake deadline and the decision time. The deadline
	// is a socket deadline, so the clock must read wall time.
	Clock model.Clock
	// DecisionClock gives the time that the route decision and the listener
	// status are judged at: the snapshot's valid_until and the deadlines of
	// its outcomes come from the state store's clock, not from a socket
	// deadline (design 4.9). Nil means Clock. app passes its control clock, so
	// that Clock is used only for socket deadlines and what is measured
	// against them.
	DecisionClock model.Clock
	// Recorder receives the connection metrics (design 9).
	Recorder model.Recorder
	// Logger and Limiter write the reject and close lines.
	Logger  *slog.Logger
	Limiter model.LogLimiter
	// Snapshots gives the snapshot in force at decision time (design 4.9).
	Snapshots model.SnapshotSource
	// Tables publishes the route tables and the settings in force.
	Tables *RouteTableStore
	// Registry applies the caps and is the handle for shutdown.
	Registry *Registry
	// Relayer relays an established connection.
	Relayer *Relayer
	// Dialer opens the upstream leg; nil means NewDialer().
	Dialer model.Dialer
	// PeerAddr returns the peer address the allow-list and the per-source cap
	// see; nil means model.DefaultPeerAddr, the connection's remote address
	// (design 11).
	PeerAddr model.PeerAddr
}

// Handler runs the connection path of design 6.1 for every accepted
// connection and is the listener status source of the admin endpoint. One
// value serves every listener. It is safe for concurrent use.
type Handler struct {
	clock     model.Clock
	decisions model.Clock
	rec       model.Recorder
	log       *slog.Logger
	limiter   model.LogLimiter
	snapshots model.SnapshotSource
	tables    *RouteTableStore
	registry  *Registry
	relayer   *Relayer
	dialer    model.Dialer
	peer      model.PeerAddr
	rejects   rejecter

	// peeks maps model.ListenerName to *atomic.Int64, the peek slots in use;
	// nodes maps model.NodeID to *nodeDial; routes maps model.RouteID to
	// *routeCount. The keys come from config, so each set is bounded; an
	// entry is never removed.
	peeks  sync.Map
	nodes  sync.Map
	routes sync.Map

	// reloaded is the relayer for a half_close_timeout that a reload set and
	// that differs from the one of relayer; see relayerFor.
	reloaded atomic.Pointer[Relayer]
}

var _ model.ListenerStatusSource = (*Handler)(nil)

// NewHandler returns a Handler. It fails when a dependency is missing.
func NewHandler(o HandlerOptions) (*Handler, error) {
	switch {
	case o.Clock == nil:
		return nil, errors.New("proxy: handler: no clock given; pass model.NewSystemClock()")
	case o.Recorder == nil:
		return nil, errors.New("proxy: handler: no recorder given; pass the metrics recorder")
	case o.Logger == nil:
		return nil, errors.New("proxy: handler: no logger given; pass the process logger")
	case o.Limiter == nil:
		return nil, errors.New("proxy: handler: no log limiter given; pass model.NewLogLimiter")
	case o.Snapshots == nil:
		return nil, errors.New("proxy: handler: no snapshot source given; pass the state store")
	case o.Tables == nil:
		return nil, errors.New("proxy: handler: no route table store given; pass NewRouteTableStore")
	case o.Registry == nil:
		return nil, errors.New("proxy: handler: no registry given; pass NewRegistry")
	case o.Relayer == nil:
		return nil, errors.New("proxy: handler: no relayer given; pass NewRelayer")
	}
	h := &Handler{
		clock:     o.Clock,
		decisions: o.DecisionClock,
		rec:       o.Recorder,
		log:       o.Logger.With(slog.String("component", logComponent)),
		limiter:   o.Limiter,
		snapshots: o.Snapshots,
		tables:    o.Tables,
		registry:  o.Registry,
		relayer:   o.Relayer,
		dialer:    o.Dialer,
		peer:      o.PeerAddr,
	}
	if h.decisions == nil {
		h.decisions = h.clock
	}
	if h.dialer == nil {
		h.dialer = NewDialer()
	}
	if h.peer == nil {
		h.peer = model.DefaultPeerAddr
	}
	h.rejects = rejecter{rec: h.rec, log: h.log, limiter: h.limiter}
	return h, nil
}

// peekSlots returns the peek slots in use of a listener.
func (h *Handler) peekSlots(name model.ListenerName) *atomic.Int64 {
	if v, ok := h.peeks.Load(name); ok {
		return v.(*atomic.Int64)
	}
	v, _ := h.peeks.LoadOrStore(name, new(atomic.Int64))
	return v.(*atomic.Int64)
}

// node returns the dial state of a node.
func (h *Handler) node(id model.NodeID) *nodeDial {
	if v, ok := h.nodes.Load(id); ok {
		return v.(*nodeDial)
	}
	v, _ := h.nodes.LoadOrStore(id, new(nodeDial))
	return v.(*nodeDial)
}

// Handle runs the connection path of one accepted connection (design 6.1)
// and returns when the connection has closed. bind is the bind address of
// the socket that accepted it. The steps, in order:
//
//   - the source allow-list on the peer address (6.2);
//   - the caps: global, listener, per source (6.5);
//   - the absolute handshake deadline starts (handshake_timeout): every
//     later wait of the handshake is under it;
//   - on an SNI listener, a peek slot and the peek of the ClientHello (6.3);
//   - the route's outcome from the snapshot in force now, after the peek and
//     just before the dial, with the outcome's deadline and valid_until
//     compared with the clock (4.7, 4.9; R24, R28);
//   - a dial slot of the node and the dial (6.4);
//   - the relay, which replays the peeked bytes under the handshake deadline
//     and clears every deadline (E56);
//   - close, count, log.
//
// The transparent step of 6.1 (peer routable?) belongs to the transparent
// work (6.7) and is not here.
//
// Every refusal resets the client (R25: accept and reset at once); an
// established connection is never closed by a routing change, since nothing
// after the dial reads a snapshot again (R25).
//
// A shutdown stop reaches the connection in every step (E56, E60): the peek
// sets its read deadline through the Stopper, which keeps the deadline of a
// stop, and the stop cancels a dial in flight. Such a connection is closed
// with a FIN, without a reject reason (E58).
//
// Both sockets are closed on every way out, a panic included: the accept
// loop recovers a panic of this path, logs it and goes on (E60).
func (h *Handler) Handle(client *net.TCPConn, bind string) {
	// Every return below has closed its sockets already, so this step does
	// something only when the path panicked: the path handles the bytes of
	// an untrusted client, and a panic must end this connection and no other
	// (E60). The close is abortive then, as for an error (design 6.4).
	var up *net.TCPConn
	defer func() {
		resetConn(client)
		if up != nil {
			resetConn(up)
		}
	}()
	tables := h.tables.Load()
	table, ok := tables.ForBind(bind)
	if !ok {
		// A reload removed the bind address between the accept and here: the
		// listening socket is closing (design 7). Open point: the design names
		// no reason for it; the connection has no listener to count under,
		// so it is reset without a reject reason and without a counter.
		resetConn(client)
		h.log.LogAttrs(context.Background(), slog.LevelDebug, "connection reset: its bind address left the configuration",
			slog.String("bind", bind))
		return
	}
	spec, set := table.spec, tables.settings
	listener := string(spec.Name)

	// The peer address as the allow-list and the per-source cap see it:
	// through the hook, unmapped and without a zone (design 6.2, 6.5).
	peer := h.peer(client)
	remote, _ := netip.ParseAddrPort(client.RemoteAddr().String())
	x := rejection{
		listener: spec.Name,
		client:   netip.AddrPortFrom(SourceKey(peer), remote.Port()),
		policy:   set.LogConnections,
	}

	// The allow-list is the first step after accept (6.2, E19): a denied
	// source takes no cap, no peek slot and no dial, and counts only in
	// connection_rejects_total.
	if !h.allowSource(client, spec.AllowSources, peer, x) {
		return
	}

	// The caps (6.5). The stop handle is the registry's close function (E56).
	stop := NewStopper(client)
	entry, capReason := h.registry.Admit(Admission{
		Listener:       spec.Name,
		Client:         x.client,
		Close:          stop.Stop,
		MaxConnections: set.Limits.MaxConnections,
		MaxListener:    spec.MaxConnections,
		MaxPerSource:   set.Limits.MaxPerSource,
	})
	if entry == nil {
		x.reason = capReason
		h.rejects.reject(client, x)
		return
	}
	defer entry.Release()
	// A connection admitted after the close of the rest has begun is stopped
	// at once (design 8 step 5): Admit has run the stop already, so no step
	// of the handshake is started (E56).
	if stop.Stopped() {
		h.closeStopped(listener, client, nil)
		return
	}

	// The handshake deadline is absolute: one point in time for the peek,
	// the dial and the replay of the peeked bytes (6.1).
	start := h.clock.Now()
	deadline := start.Add(set.Limits.HandshakeTimeout)

	// A reload changes the keepalive for new connections (design 7), so the
	// client leg gets the values in force now, not those of the bind.
	ka := set.Keepalive
	if err := SetLegOptions(client, ka.Client, ka.UserTimeoutFor(ka.Client)); err != nil {
		h.warnOptions(listener, "client", err)
	}

	var peek PeekResult
	byHandshake := false
	if table.SNI() {
		// The peek has one absolute deadline: the earlier of peek_timeout and
		// the handshake deadline (6.3, E55).
		peekDeadline := start.Add(table.PeekTimeout())
		if deadline.Before(peekDeadline) {
			peekDeadline, byHandshake = deadline, true
		}
		// The peek gets the connection behind its stop guard: the read
		// deadline it sets and clears never replaces the one of a stop (E60).
		var slot bool
		peek, slot = h.peekWithSlot(stopGuard{TCPConn: client, stop: stop}, spec.Name, set.Limits.MaxPeeks,
			peekDeadline)
		if !slot {
			x.reason = model.RejectPeekSlots
			h.rejects.reject(client, x)
			return
		}
	}
	// A stop during the peek ended it through the read deadline, like a
	// timeout; the flag says what happened (E56, E60).
	if stop.Stopped() {
		h.closeStopped(listener, client, nil)
		return
	}
	d := table.Decide(peek)
	if d.Result != "" {
		h.rec.Inc(model.CounterSNIPeek, listener, d.Result.String())
	}
	if peek.Kind == HelloSNI {
		x.sni, x.hasSNI = peek.ServerName, true
	}
	if !d.Routed() {
		x.reason = d.Reject
		if x.reason == model.RejectPeekTimeout && byHandshake {
			// The handshake deadline was the earlier one (E55).
			x.reason = model.RejectHandshakeTimeout
		}
		h.rejects.reject(client, x)
		return
	}
	x.route, x.hasRoute = d.Route.ID, true

	// Decision time: after the peek and just before the dial (4.9, E39). The
	// snapshot is loaded once, here; Decide compares valid_until and the
	// outcome's deadline with the clock (4.7; R24, R28), and finds the route
	// by index and id, for the VPN and target that the table selects (E52): a
	// reload during the peek can have published a snapshot in which the id is
	// another route. A Dial of a node that the snapshot describes otherwise
	// than the tables is refused the same way. Before the first publish the
	// snapshot is the initial one: every route is Refuse(starting) and
	// valid_until is not set, so it is not applied.
	now := h.clock.Now()
	if !now.Before(deadline) {
		// The handshake deadline has passed before the dial: nothing is
		// dialled (work order: "the deadlines are checked then").
		x.reason = model.RejectHandshakeTimeout
		h.rejects.reject(client, x)
		return
	}
	out, addrs := tables.decide(h.snapshots.Snapshot(), d.Route, h.decisions.Now())
	counts := h.routeCount(d.Route.ID)
	if !out.IsDial() {
		reason := out.Reason
		if !reason.Valid() {
			// A reason outside the list counts as signal-lost (E53).
			reason = model.ReasonSignalLost
		}
		counts.refused.Add(1)
		x.reason = reason.Reject()
		h.rejects.reject(client, x)
		return
	}
	x.node, x.hasNode = out.Node, true

	// The dial: a slot of the node, the addresses of the snapshot, the port
	// of the listener or the node's override (6.4). up is the variable of the
	// deferred close above.
	var slot bool
	var err error
	up, slot, err = h.dialWithSlot(set.Limits.MaxDialsPerNode, dialRequest{
		listener:  spec.Name,
		node:      out.Node,
		addrs:     addrs.Host,
		port:      spec.PortFor(out.Node),
		deadline:  deadline,
		timeout:   set.Limits.DialTimeout,
		keepalive: ka.Upstream,
		stop:      stop,
	})
	if !slot {
		x.reason = model.RejectDialSlots
		h.rejects.reject(client, x)
		return
	}
	if err != nil {
		if stop.Stopped() {
			// The stop cancelled the dial, or came while it failed: the
			// connection ends as a stopped one and not as a failed dial
			// (E58, E60).
			h.closeStopped(listener, client, nil)
			return
		}
		x.reason, x.cause = model.RejectDialFailed, err
		if !h.clock.Now().Before(deadline) {
			// The dial ran into the handshake deadline, not only into
			// dial_timeout (6.1: every wait is under the one deadline).
			// Open point: 6.1 says "failure: reset" for the dial without
			// naming which of the two reasons applies here; the failed dial
			// itself is still counted in dial_errors_total.
			x.reason = model.RejectHandshakeTimeout
		}
		h.rejects.reject(client, x)
		return
	}
	stop.SetUpstream(up)
	if err := SetLegOptions(up, ka.Upstream, ka.UserTimeoutFor(ka.Upstream)); err != nil {
		h.warnOptions(listener, "upstream", err)
	}
	if stop.Stopped() {
		h.closeStopped(listener, client, up)
		return
	}
	local, _ := netip.ParseAddrPort(up.LocalAddr().String())
	entry.SetTarget(d.Route.ID, out.Node, local)

	// The connection reaches the relay (E51). The relay writes the peeked
	// bytes under the handshake deadline, clears every deadline and returns
	// when both sockets are closed (E56).
	h.rec.Inc(model.CounterConnections, listener, model.ConnectionRelayed.String())
	counts.connections.Add(1)
	res := h.relayerFor(set.Limits.HalfCloseTimeout).Relay(client, up, peek.Recorded, deadline, stop)

	// The byte counts are added when the connection closes; the preface is
	// part of to-upstream (6.4, E56).
	toUpstream := res.ToUpstream + int64(res.Preface)
	h.rec.Add(model.CounterClosedConnectionBytes, float64(toUpstream), listener, model.DirectionToUpstream.String())
	h.rec.Add(model.CounterClosedConnectionBytes, float64(res.ToClient), listener, model.DirectionToClient.String())
	h.logClose(closeLine{
		x:          x,
		local:      local,
		duration:   h.clock.Now().Sub(start),
		toUpstream: toUpstream,
		toClient:   res.ToClient,
		reason:     res.Reason,
		err:        res.Err,
	})
}

// relayerFor returns the relayer for the half_close_timeout in force: the
// one the handler was built with, or, after a reload that changed the
// value, one with the same clock and copy step and the new timeout (design
// 7 step 3: new limits and timers apply to new connections; established
// connections keep the relayer they started with). A value that is not
// positive, the zero Settings, keeps the handler's relayer. A Relayer holds
// no state, so two connections that build one at the same moment do no harm.
func (h *Handler) relayerFor(halfClose time.Duration) *Relayer {
	if halfClose <= 0 || halfClose == h.relayer.halfClose {
		return h.relayer
	}
	if r := h.reloaded.Load(); r != nil && r.halfClose == halfClose {
		return r
	}
	r := &Relayer{clock: h.relayer.clock, halfClose: halfClose, copy: h.relayer.copy}
	h.reloaded.Store(r)
	return r
}

// peekWithSlot takes a peek slot of the listener, peeks and gives the slot
// back (design 6.3: one peek slot of the listener held). It reports false,
// without reading, when every slot is taken. client is the connection behind
// its stop guard (E60).
func (h *Handler) peekWithSlot(client net.Conn, listener model.ListenerName, limit int,
	deadline time.Time) (PeekResult, bool) {
	slots := h.peekSlots(listener)
	if !reserve(slots, int64(limit)) {
		return PeekResult{}, false
	}
	defer slots.Add(-1)
	return Peek(client, deadline), true
}

// dialWithSlot takes a dial slot of the node, dials and gives the slot back
// (design 6.4: max_dials_per_node). It reports false, without dialling, when
// every slot is taken. The slot is free again before the relay writes the
// peeked bytes: that write is the relay's (E56) and is bounded by the same
// handshake deadline.
func (h *Handler) dialWithSlot(limit int, q dialRequest) (*net.TCPConn, bool, error) {
	nd := h.node(q.node)
	if !reserve(&nd.slots, int64(limit)) {
		return nil, false, nil
	}
	defer nd.slots.Add(-1)
	up, err := h.dial(nd, q)
	return up, true, err
}

// closeStopped ends a connection that the shutdown stop reached during its
// handshake (design 8 step 5: a connection admitted after the close of the
// rest has begun is stopped at once). It closes gracefully, without a
// linger setting, like the stop of a relayed connection. Design 8 and 9
// name no result for it: it was not relayed and no reject reason applies,
// so it counts in neither connections_total result and has no reject line.
func (h *Handler) closeStopped(listener string, client, up *net.TCPConn) {
	_ = client.Close()
	if up != nil {
		_ = up.Close()
	}
	h.log.LogAttrs(context.Background(), slog.LevelDebug, "connection closed by shutdown during the handshake",
		slog.String("listener", listener))
}

// warnOptions logs that the socket options of a leg could not be set; the
// connection goes on without them. Open point: design 6.4 names no outcome
// for this failure and no reject reason fits it. In practice the socket is
// already closed or reset then, and the next step of the path ends the
// connection under its own reason.
func (h *Handler) warnOptions(listener, leg string, err error) {
	if !h.limiter.Allow("options|" + listener + "|" + leg) {
		return
	}
	h.log.LogAttrs(context.Background(), slog.LevelWarn, "socket options not set",
		slog.String("listener", listener),
		slog.String("leg", leg),
		slog.String("error", err.Error()))
}

// closeLine is the close log line of one relayed connection (design 9).
type closeLine struct {
	// x carries what the path learned: listener, client, route, node, SNI.
	x          rejection
	local      netip.AddrPort
	duration   time.Duration
	toUpstream int64
	toClient   int64
	reason     CloseReason
	err        error
}

// closeFailed reports whether a close reason is a failure for
// log.connections `errors`.
func closeFailed(r CloseReason) bool {
	switch r {
	case CloseReset, CloseError, CloseHalfCloseTimeout, ClosePrefaceFailed:
		return true
	}
	return false
}

// logClose writes the close line (design 9): DEBUG per connection; with
// log.connections `all` every close is INFO, with `errors` the failed ones
// are INFO and rate-limited per listener and close reason.
func (h *Handler) logClose(c closeLine) {
	listener := string(c.x.listener)
	level := slog.LevelDebug
	limited := false
	switch {
	case c.x.policy == model.LogConnectionsAll:
		level = slog.LevelInfo
	case c.x.policy == model.LogConnectionsErrors && closeFailed(c.reason):
		level, limited = slog.LevelInfo, true
	}
	if !h.log.Enabled(context.Background(), level) {
		return
	}
	if limited && !h.limiter.Allow("close|"+listener+"|"+c.reason.String()) {
		return
	}
	attrs := []slog.Attr{
		slog.String("listener", listener),
		slog.String("client", c.x.client.String()),
		slog.String("route", string(c.x.route.Route)),
		slog.String("node", c.x.node.String()),
		slog.String("upstream_local", c.local.String()),
		slog.Duration("duration", c.duration),
		slog.Int64("bytes_to_upstream", c.toUpstream),
		slog.Int64("bytes_to_client", c.toClient),
		slog.String("reason", c.reason.String()),
	}
	if c.x.hasSNI {
		attrs = append(attrs, slog.String("sni", sniAttr(c.x.sni)))
	}
	if c.err != nil {
		attrs = append(attrs, slog.String("error", model.BrokerText(c.err.Error())))
	}
	h.log.LogAttrs(context.Background(), level, "connection closed", attrs...)
}
