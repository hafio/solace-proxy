package proxy

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// shardCount is the number of shards of the connection table (design 6.5).
const shardCount = 64

// closeStepFloor is the shortest interval between two steps of CloseAll, so
// that a spread over many connections does not spin a timer per connection.
const closeStepFloor = time.Millisecond

// RegistryOptions are the dependencies of a Registry.
type RegistryOptions struct {
	// Clock stamps the start time of a connection and paces CloseAll.
	Clock model.Clock
	// Recorder receives the connections_open gauge of each listener.
	Recorder model.Recorder
}

// Admission is one connection asking for a place (design 6.1, 6.5). The caps
// come with the request, taken from the configuration in force, so a reload
// applies new caps to new connections without a call to the registry
// (design 7).
type Admission struct {
	// Listener is the listener that accepted the connection.
	Listener model.ListenerName
	// Client is the client address. Its IP address, unmapped and without a
	// zone, is the key of the per-source cap (design 6.2, 6.5).
	Client netip.AddrPort
	// Close stops the connection gracefully: the Stop of its Stopper. It is
	// called at most once: by CloseAll from its own goroutine, or by Admit
	// itself when CloseAll has begun already. It must not be nil.
	Close func()
	// MaxConnections is limits.max_connections, the global cap. It is always
	// a cap: config keeps it in 1..1000000 and 0 admits nothing.
	MaxConnections int
	// MaxListener is the listener's max_connections; 0 means no cap.
	MaxListener int
	// MaxPerSource is limits.max_per_source; 0 turns the cap off.
	MaxPerSource int
}

// ConnInfo is what the connection table holds about one connection (design
// 6.5), next to its close function.
type ConnInfo struct {
	// ID numbers the connections in the order they were admitted, from 1.
	ID       uint64
	Listener model.ListenerName
	// Route, Node and UpstreamLocal are zero until SetTarget.
	Route         model.RouteID
	Node          model.NodeID
	Client        netip.AddrPort
	UpstreamLocal netip.AddrPort
	Start         time.Time
}

// Registry counts and lists the open connections (design 6.5). It applies
// the global, the listener and the per-source cap, and it is the handle for
// shutdown (design 8 steps 4 and 5). Routing changes never close through it
// in v1. It is safe for concurrent use.
type Registry struct {
	clock model.Clock
	rec   model.Recorder

	// open is the number of open connections; nextID numbers them.
	open   atomic.Int64
	nextID atomic.Uint64
	// closing is set when CloseAll begins and stays set: from then on Admit
	// stops a connection as soon as it is in the table.
	closing atomic.Bool
	// listeners maps model.ListenerName to *listenerCount. An entry is never
	// removed: listener names come from config, so the set is bounded.
	listeners sync.Map
	shards    [shardCount]shard

	// waitMu guards idle, which Wait creates and the last release closes.
	waitMu sync.Mutex
	idle   chan struct{}
}

// shard is one of the shards of the connection table, with its own mutex.
// The entries are keyed by connection id and live in the shard of their id;
// the per-source counts live in the shard of the hash of the address. A map
// lookup replaces the scan over all connections that a single list needs.
type shard struct {
	mu      sync.Mutex
	entries map[uint64]*Entry
	sources map[netip.Addr]int
}

// listenerCount is the open count of one listener.
type listenerCount struct {
	name string
	open atomic.Int64
	// removed is set while no listener of the configuration has this name: its
	// gauge is forgotten once the count is 0 (design 7).
	removed atomic.Bool
	// mu orders the gauge updates, see publish.
	mu sync.Mutex
}

// publish sets the connections_open gauge to the current count. Every change
// of the count is followed by a publish, and the mutex puts them in an
// order: the publish that runs last reads the count after every change
// before it, so the gauge never rests on a stale value.
func (l *listenerCount) publish(rec model.Recorder) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.open.Load()
	if n == 0 && l.removed.Load() {
		rec.Forget(model.GaugeConnectionsOpen, l.name)
		return
	}
	rec.Set(model.GaugeConnectionsOpen, float64(n), l.name)
}

// Entry is the registry's handle of one admitted connection.
type Entry struct {
	reg      *Registry
	listener *listenerCount
	source   netip.Addr
	closeFn  func()
	closing  sync.Once
	released atomic.Bool
	// info is guarded by the mutex of the shard of info.ID; ID, Listener,
	// Client and Start never change.
	info ConnInfo
}

// NewRegistry returns an empty Registry.
func NewRegistry(o RegistryOptions) (*Registry, error) {
	if o.Clock == nil {
		return nil, errors.New("proxy: registry: no clock given; pass model.NewSystemClock()")
	}
	if o.Recorder == nil {
		return nil, errors.New("proxy: registry: no recorder given; pass the metrics recorder")
	}
	r := &Registry{clock: o.Clock, rec: o.Recorder}
	for i := range r.shards {
		r.shards[i].entries = make(map[uint64]*Entry)
		r.shards[i].sources = make(map[netip.Addr]int)
	}
	return r, nil
}

// SourceKey returns the key of the per-source cap and of the allow-list for
// a peer address: unmapped (an IPv4-mapped IPv6 address becomes IPv4) and
// without an IPv6 zone (design 6.2, 6.5).
func SourceKey(addr netip.Addr) netip.Addr {
	return addr.Unmap().WithZone("")
}

// Admit applies the caps in the order of design 6.1: global, listener, per
// source. Under every cap it returns the entry of the connection, which the
// caller releases when the connection has closed. At a cap it returns nil
// and the reject reason; the caller resets and counts the connection. Once
// CloseAll has begun, an admitted connection is stopped before Admit
// returns: its close function has run.
func (r *Registry) Admit(a Admission) (*Entry, model.RejectReason) {
	if a.Close == nil {
		panic("proxy: registry: Admission.Close is nil; pass the function that closes the connection")
	}
	lc := r.listener(a.Listener)
	source := SourceKey(a.Client.Addr())
	// One exit for both refusals: the refusal of take needs a race between
	// full and take, which no test can force through Admit.
	reason := r.full(a, lc, source)
	if reason == "" {
		reason = r.take(a, lc, source)
	}
	if reason != "" {
		return nil, reason
	}
	e := &Entry{reg: r, listener: lc, source: source, closeFn: a.Close}
	e.info = ConnInfo{ID: r.nextID.Add(1), Listener: a.Listener, Client: a.Client, Start: r.clock.Now()}
	sh := r.entryShard(e.info.ID)
	sh.mu.Lock()
	sh.entries[e.info.ID] = e
	sh.mu.Unlock()
	lc.publish(r.rec)
	// The entry is in the table before the flag is read, and CloseAll sets
	// the flag before it lists the table: one of the two closes it.
	if r.closing.Load() {
		r.closeEntry(e.info.ID)
	}
	return e, ""
}

// listenerLimit returns the listener cap of an admission; 0 means none.
func listenerLimit(a Admission) int64 {
	if a.MaxListener > 0 {
		return int64(a.MaxListener)
	}
	return math.MaxInt64
}

// full looks at the caps with plain reads, in the order of design 6.1, and
// names the first one that is reached. It reserves nothing, so a connection
// that is refused here takes no place, not even for a moment, and changes
// no gauge.
func (r *Registry) full(a Admission, lc *listenerCount, source netip.Addr) model.RejectReason {
	if r.open.Load() >= int64(a.MaxConnections) {
		return model.RejectCapGlobal
	}
	if lc.open.Load() >= listenerLimit(a) {
		return model.RejectCapListener
	}
	if a.MaxPerSource > 0 && r.sourceCount(source) >= a.MaxPerSource {
		return model.RejectCapSource
	}
	return ""
}

// take reserves the places of a connection; it is the exact guard behind
// full. The listener count comes last, so it never holds a place that is
// given back and the gauge needs no update on a refusal. What remains:
// between full and take another admission can take the last place of a cap;
// then the reason is that of the reservation that failed, and for the
// moment until the global place is given back a third admission that races
// with both can still be refused with cap-global one connection early.
func (r *Registry) take(a Admission, lc *listenerCount, source netip.Addr) model.RejectReason {
	if !reserve(&r.open, int64(a.MaxConnections)) {
		return model.RejectCapGlobal
	}
	if !r.reserveSource(source, a.MaxPerSource) {
		r.releaseOpen()
		return model.RejectCapSource
	}
	if !reserve(&lc.open, listenerLimit(a)) {
		r.releaseSource(source)
		r.releaseOpen()
		return model.RejectCapListener
	}
	return ""
}

// reserve adds one to n unless n has reached limit.
func reserve(n *atomic.Int64, limit int64) bool {
	for {
		cur := n.Load()
		if cur >= limit {
			return false
		}
		if n.CompareAndSwap(cur, cur+1) {
			return true
		}
	}
}

// SetListeners tells the registry which listener names the configuration in
// force has, at a reload commit (design 7). The connections_open series of a
// listener that is gone is removed as soon as its count is 0 -- at once when
// it is already 0 -- and comes back if the name returns. The counters and the
// histogram keep their series until a restart.
func (r *Registry) SetListeners(names []model.ListenerName) {
	keep := make(map[model.ListenerName]bool, len(names))
	for _, n := range names {
		keep[n] = true
	}
	r.listeners.Range(func(k, v any) bool {
		lc := v.(*listenerCount)
		lc.removed.Store(!keep[k.(model.ListenerName)])
		lc.publish(r.rec)
		return true
	})
}

// listener returns the count of a listener and creates it on first use.
func (r *Registry) listener(name model.ListenerName) *listenerCount {
	if v, ok := r.listeners.Load(name); ok {
		return v.(*listenerCount)
	}
	v, _ := r.listeners.LoadOrStore(name, &listenerCount{name: string(name)})
	return v.(*listenerCount)
}

// entryShard returns the shard of a connection id.
func (r *Registry) entryShard(id uint64) *shard {
	return &r.shards[id%shardCount]
}

// sourceShard returns the shard of a source address: FNV-1a over its 16
// bytes.
func (r *Registry) sourceShard(source netip.Addr) *shard {
	h := uint32(2166136261)
	for _, b := range source.As16() {
		h = (h ^ uint32(b)) * 16777619
	}
	return &r.shards[h%shardCount]
}

// reserveSource counts one more connection of source unless the source has
// reached limit; 0 means no limit. The count is kept while the cap is off
// too, so that a reload that turns the cap on finds it correct.
func (r *Registry) reserveSource(source netip.Addr, limit int) bool {
	sh := r.sourceShard(source)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if limit > 0 && sh.sources[source] >= limit {
		return false
	}
	sh.sources[source]++
	return true
}

// sourceCount returns the number of open connections of source.
func (r *Registry) sourceCount(source netip.Addr) int {
	sh := r.sourceShard(source)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	return sh.sources[source]
}

// releaseSource takes one connection off the count of source.
func (r *Registry) releaseSource(source netip.Addr) {
	sh := r.sourceShard(source)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if sh.sources[source] <= 1 {
		delete(sh.sources, source)
		return
	}
	sh.sources[source]--
}

// releaseOpen takes one connection off the global count and wakes the
// waiters when it was the last. A place that Admit reserved and gave back
// goes through here too, so that it never strands a waiter.
func (r *Registry) releaseOpen() {
	if r.open.Add(-1) != 0 {
		return
	}
	r.waitMu.Lock()
	defer r.waitMu.Unlock()
	if r.idle != nil && r.open.Load() == 0 {
		close(r.idle)
		r.idle = nil
	}
}

// ID returns the connection id.
func (e *Entry) ID() uint64 { return e.info.ID }

// SetTarget records what is known once the upstream is dialled: the route,
// the node and the local address of the upstream leg.
func (e *Entry) SetTarget(route model.RouteID, node model.NodeID, upstreamLocal netip.AddrPort) {
	sh := e.reg.entryShard(e.info.ID)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	e.info.Route, e.info.Node, e.info.UpstreamLocal = route, node, upstreamLocal
}

// Info returns what the table holds about the connection.
func (e *Entry) Info() ConnInfo {
	sh := e.reg.entryShard(e.info.ID)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	return e.info
}

// Release takes the connection out of the table and frees its place under
// every cap. The caller calls it when the connection has closed; a second
// call does nothing.
func (e *Entry) Release() {
	if !e.released.CompareAndSwap(false, true) {
		return
	}
	r := e.reg
	sh := r.entryShard(e.info.ID)
	sh.mu.Lock()
	delete(sh.entries, e.info.ID)
	sh.mu.Unlock()
	r.releaseSource(e.source)
	e.listener.open.Add(-1)
	e.listener.publish(r.rec)
	r.releaseOpen()
}

// OpenTotal returns the number of open connections.
func (r *Registry) OpenTotal() int64 { return r.open.Load() }

// Open returns the number of connections open on a listener.
func (r *Registry) Open(listener model.ListenerName) int64 {
	v, ok := r.listeners.Load(listener)
	if !ok {
		return 0
	}
	return v.(*listenerCount).open.Load()
}

// Conns lists the open connections in the order they were admitted.
func (r *Registry) Conns() []ConnInfo {
	var out []ConnInfo
	for i := range r.shards {
		sh := &r.shards[i]
		sh.mu.Lock()
		for _, e := range sh.entries {
			out = append(out, e.info)
		}
		sh.mu.Unlock()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Wait blocks until no connection is open, the drain of design 8 step 4. It
// returns nil then, and an error that wraps the context's error when ctx
// ends first; the caller bounds ctx with shutdown.drain_timeout. Only
// admitted connections count: an accept handler that has a connection but
// has not reached Admit yet is not seen, so Wait can return while one is
// still on its way.
func (r *Registry) Wait(ctx context.Context) error {
	idle := r.idleSignal()
	if idle == nil {
		return nil
	}
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("proxy: registry: %d connections still open when the wait ended: %w; "+
			"close them with CloseAll", r.open.Load(), ctx.Err())
	}
}

// CloseAll calls the close function of every connection that is open now,
// in the order they were admitted, spread evenly over spread: connection i
// of n closes at i * spread / n, the first at once, so that the reconnects
// do not hit the remaining instances in one burst (design 8 step 5). It
// returns when the last one is stopped, or when no connection is open any
// more, with the number of close functions it called. A connection that ends
// on its own before its turn is skipped.
// From the moment CloseAll begins, a connection that is admitted later is
// stopped by Admit at once, for the rest of the process. The stop is
// graceful: the close function is the Stop of the connection's Stopper,
// and a relay in flight ends with CloseProxy.
func (r *Registry) CloseAll(spread time.Duration) int {
	r.closing.Store(true)
	conns := r.Conns()
	n := len(conns)
	if n == 0 {
		return 0
	}
	closed, next := 0, 0
	closeDue := func(elapsed time.Duration) {
		for next < n && dueAt(spread, next, n) <= elapsed {
			if r.closeEntry(conns[next].ID) {
				closed++
			}
			next++
		}
	}
	if spread <= 0 {
		closeDue(0)
		return closed
	}
	step := spread / time.Duration(n)
	if step < closeStepFloor {
		step = closeStepFloor
	}
	if step > spread {
		step = spread
	}
	start := r.clock.Now()
	tk := r.clock.NewTicker(step)
	defer tk.Stop()
	closeDue(0)
	// The wait for the next due time ends at once when no connection is left,
	// as the drain does: a connection that ended on its own has no turn.
	for idle := r.idleSignal(); next < n && idle != nil; {
		select {
		case <-tk.C():
			// The clock is read on every tick, so a tick that came late or was
			// dropped closes everything that is due by now.
			closeDue(r.clock.Now().Sub(start))
		case <-idle:
			idle = nil
		}
	}
	return closed
}

// idleSignal returns the channel that is closed when the last open connection
// ends, or nil when none is open.
func (r *Registry) idleSignal() <-chan struct{} {
	r.waitMu.Lock()
	defer r.waitMu.Unlock()
	if r.open.Load() == 0 {
		return nil
	}
	if r.idle == nil {
		r.idle = make(chan struct{})
	}
	return r.idle
}

// dueAt returns i * spread / n without overflow; 0 for a spread of 0 or less.
func dueAt(spread time.Duration, i, n int) time.Duration {
	if spread <= 0 {
		return 0
	}
	k, m := time.Duration(i), time.Duration(n)
	return spread/m*k + spread%m*k/m
}

// closeEntry calls the close function of a connection that is still in the
// table, outside the shard lock. It reports whether it called the function:
// not when the connection is gone or was closed by an earlier CloseAll.
func (r *Registry) closeEntry(id uint64) bool {
	sh := r.entryShard(id)
	sh.mu.Lock()
	e := sh.entries[id]
	sh.mu.Unlock()
	if e == nil {
		return false
	}
	called := false
	e.closing.Do(func() {
		called = true
		e.closeFn()
	})
	return called
}
