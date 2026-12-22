package proxy

import (
	"context"
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// The names of the accept path tests. A bind is only the key of a route
// table here: the tests hand connections to Handler.Handle themselves.
const (
	bindPlain = "plain"
	bindSNI   = "sni"
	bindOther = "other"
	hostSNI   = "orders.example.com"
)

// node returns the id of a node of the test site.
func node(name string) model.NodeID {
	return model.NodeID{Site: "dc1", Name: model.NodeName(name)}
}

// nodeView is a node with its cached addresses, as a snapshot holds it.
func nodeView(name string, addrs ...string) model.NodeView {
	v := model.NodeView{Spec: model.NodeSpec{Site: "dc1", Name: model.NodeName(name)}}
	for _, a := range addrs {
		v.Addresses.Host = append(v.Addresses.Host, netip.MustParseAddr(a))
	}
	return v
}

// plainListener is a listener without SNI and with one route.
func plainListener(name, bind string, port int) model.ListenerSpec {
	return model.ListenerSpec{
		Name:        model.ListenerName(name),
		Bind:        bind,
		Protocol:    model.ProtocolTCP,
		BackendPort: port,
		SourceMode:  model.SourceProxy,
		Routes:      []model.RouteSpec{{Name: "main"}},
	}
}

// sniListener is an SNI listener with the route `orders` for hostSNI; both
// policies reject.
func sniListener(name, bind string, port int, peekTimeout time.Duration) model.ListenerSpec {
	return model.ListenerSpec{
		Name:        model.ListenerName(name),
		Bind:        bind,
		Protocol:    model.ProtocolTCPS,
		BackendPort: port,
		SourceMode:  model.SourceProxy,
		SNI:         &model.SNIPolicy{PeekTimeout: peekTimeout, NoSNI: model.SNIReject, UnknownSNI: model.SNIReject},
		Routes:      []model.RouteSpec{{Name: "orders", Host: hostSNI}},
	}
}

// scriptDialer is the injected model.Dialer: it records every dial and
// dials for real unless the test scripts something else.
type scriptDialer struct {
	real model.Dialer

	mu    sync.Mutex
	calls []model.DialSpec
	// fail returns the error of a dial; nil means dial for real.
	fail func(spec model.DialSpec) error
	// hole reports whether a dial hangs like a blackholed address: it then
	// reports itself on entered and waits for release.
	hole func(spec model.DialSpec) bool
	// conn, when set, is returned instead of a dialled connection.
	conn net.Conn
	// closeDialled closes the dialled connection before it is returned.
	closeDialled bool
	// dialled runs when a dial for real has connected, before the connection
	// is returned: the instant between the dial and the next step.
	dialled func()

	entered chan model.DialSpec
	release chan struct{}
}

func newScriptDialer() *scriptDialer {
	return &scriptDialer{real: NewDialer(), entered: make(chan model.DialSpec, 16), release: make(chan struct{})}
}

func (d *scriptDialer) DialContext(ctx context.Context, spec model.DialSpec) (net.Conn, error) {
	d.mu.Lock()
	d.calls = append(d.calls, spec)
	fail, hole, conn, closeDialled, dialled := d.fail, d.hole, d.conn, d.closeDialled, d.dialled
	d.mu.Unlock()
	if hole != nil && hole(spec) {
		d.entered <- spec
		select {
		case <-ctx.Done():
		case <-d.release:
		}
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}
	}
	if fail != nil {
		if err := fail(spec); err != nil {
			return nil, err
		}
	}
	if conn != nil {
		return conn, nil
	}
	c, err := d.real.DialContext(ctx, spec)
	if err == nil && closeDialled {
		_ = c.Close()
	}
	if err == nil && dialled != nil {
		dialled()
	}
	return c, err
}

// set changes the script under the lock.
func (d *scriptDialer) set(change func(d *scriptDialer)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	change(d)
}

// dials returns the specs of the dials so far.
func (d *scriptDialer) dials() []model.DialSpec {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.DialSpec(nil), d.calls...)
}

// pathConfig is what a test changes about the rig before it is built.
type pathConfig struct {
	listeners []model.ListenerSpec
	settings  Settings
	nodes     []model.NodeView
	level     slog.Level
	// hook turns the scripted PeerAddr hook on; without it the handler uses
	// the default hook.
	hook bool
}

// pathRig is a Handler with everything around it: a fake clock that starts
// at the wall time (the handshake deadline is a socket deadline), a
// recording recorder, a log buffer, a settable snapshot, a registry, a relay
// and a loopback backend that stands for the broker node.
type pathRig struct {
	t       *testing.T
	clock   *testkit.FakeClock
	rec     *testkit.Recorder
	log     *logBuffer
	snaps   *testkit.SnapshotHolder
	store   *RouteTableStore
	reg     *Registry
	h       *Handler
	dialer  *scriptDialer
	backend *net.TCPListener
	cfg     pathConfig
	// peers feeds the scripted PeerAddr hook: one address per connection.
	peers chan netip.Addr
	wg    sync.WaitGroup
}

// backendPort returns the port of a loopback listener.
func backendPort(l net.Listener) int {
	return l.Addr().(*net.TCPAddr).Port
}

// defaultSettings are settings under which nothing is refused by a limit.
func defaultSettings() Settings {
	leg := model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}
	return Settings{
		Limits: model.LimitsSpec{
			MaxConnections:   100,
			MaxPeeks:         10,
			MaxDialsPerNode:  10,
			HandshakeTimeout: time.Minute,
			DialTimeout:      5 * time.Second,
			HalfCloseTimeout: halfClose,
		},
		Keepalive:      model.KeepaliveSpec{Client: leg, Upstream: leg, UserTimeout: 10 * time.Second},
		LogConnections: model.LogConnectionsOff,
		Topology:       model.TopologyActivePassive,
	}
}

// newPathRig builds the rig. change may be nil; without listeners the rig
// has the plain listener `smf` on bindPlain and the SNI listener `tls` on
// bindSNI, both with the backend's port, and the node `a` on loopback. The
// first snapshot dials node `a` on every route.
func newPathRig(t *testing.T, change func(c *pathConfig, port int)) *pathRig {
	t.Helper()
	g := &pathRig{
		t:      t,
		clock:  testkit.NewFakeClock(time.Now()),
		rec:    testkit.NewRecorder(),
		dialer: newScriptDialer(),
		peers:  make(chan netip.Addr, 16),
	}
	// Registered first, so it runs last: after the cleanups of the sockets,
	// which end every connection, every connection path has returned.
	t.Cleanup(g.wait)
	g.backend = testkit.Listen(t)
	port := backendPort(g.backend)
	g.cfg = pathConfig{
		listeners: []model.ListenerSpec{
			plainListener("smf", bindPlain, port),
			sniListener("tls", bindSNI, port, 30*time.Second),
		},
		settings: defaultSettings(),
		nodes:    []model.NodeView{nodeView("a", "127.0.0.1")},
		level:    slog.LevelDebug,
	}
	if change != nil {
		change(&g.cfg, port)
	}
	var log *slog.Logger
	log, g.log = newTestLog(g.cfg.level)
	tables, err := NewRouteTables(g.cfg.listeners, g.nodeSpecs())
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	g.store = NewRouteTableStore(tables.WithSettings(g.cfg.settings))
	g.snaps = testkit.NewSnapshotHolder(nil)
	g.publish(time.Time{}, model.DialOutcome(node("a"), time.Time{}, ""))
	g.reg, err = NewRegistry(RegistryOptions{Clock: g.clock, Recorder: g.rec})
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	o := HandlerOptions{
		Clock:     g.clock,
		Recorder:  g.rec,
		Logger:    log,
		Limiter:   model.NewLogLimiter(g.clock, time.Minute),
		Snapshots: g.snaps,
		Tables:    g.store,
		Registry:  g.reg,
		Relayer:   newTestRelayer(t, g.clock, nil),
		Dialer:    g.dialer,
	}
	if g.cfg.hook {
		o.PeerAddr = g.peerAddr
	}
	g.h, err = NewHandler(o)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return g
}

// peerAddr is the scripted PeerAddr hook: the next address of peers, or the
// remote address when the test queued none.
func (g *pathRig) peerAddr(c net.Conn) netip.Addr {
	select {
	case a := <-g.peers:
		return a
	default:
		return model.DefaultPeerAddr(c)
	}
}

// wait joins the connection paths the rig started.
func (g *pathRig) wait() {
	done := make(chan struct{})
	go func() {
		g.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(testkit.Wait):
		g.t.Errorf("a connection path did not return within %v", testkit.Wait)
	}
}

// snapshot builds a snapshot: outcomes are the routes' outcomes in the order
// of model.RouteIDs, the last one standing for the routes after it.
func (g *pathRig) snapshot(validUntil time.Time, outcomes ...model.RouteOutcome) *model.Snapshot {
	ids := model.RouteIDs(g.cfg.listeners)
	specs := model.RouteSpecs(g.cfg.listeners)
	views := make([]model.RouteView, len(ids))
	for i, id := range ids {
		views[i] = model.RouteView{ID: id, Selects: specs[i].Selection(), Outcome: outcomes[min(i, len(outcomes)-1)]}
	}
	return model.NewSnapshot(model.SnapshotData{
		Round:  model.Round{Number: 1, ValidUntil: validUntil},
		Nodes:  g.cfg.nodes,
		Routes: views,
	})
}

// swap makes listeners the configuration in force for the connection path, as
// the first step of a reload commit does: the new tables stand beside the old
// snapshot until the test publishes one (design 7).
func (g *pathRig) swap(listeners ...model.ListenerSpec) {
	g.t.Helper()
	tables, err := NewRouteTables(listeners, g.nodeSpecs())
	if err != nil {
		g.t.Fatalf("NewRouteTables: %v", err)
	}
	g.cfg.listeners = listeners
	g.store.Swap(tables.WithSettings(g.cfg.settings))
}

// nodeSpecs returns the configured nodes behind the rig's node views, which
// the route tables carry: the tables and the snapshots built from one cfg.nodes
// describe every node the same way.
func (g *pathRig) nodeSpecs() []model.NodeSpec {
	specs := make([]model.NodeSpec, len(g.cfg.nodes))
	for i, n := range g.cfg.nodes {
		specs[i] = n.Spec
	}
	return specs
}

// publish makes a new snapshot the current one.
func (g *pathRig) publish(validUntil time.Time, outcomes ...model.RouteOutcome) {
	g.snaps.Set(g.snapshot(validUntil, outcomes...))
}

// connect opens a client connection and runs the connection path on the
// proxy's end of it, as the accept loop of bind does.
func (g *pathRig) connect(bind string) *net.TCPConn {
	g.t.Helper()
	c, pc := testkit.Pair(g.t)
	client, proxied := tcp(g.t, c), tcp(g.t, pc)
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		g.h.Handle(proxied, bind)
	}()
	return client
}

// connectFrom is connect with the peer address the hook presents.
func (g *pathRig) connectFrom(bind, peer string) *net.TCPConn {
	g.t.Helper()
	g.peers <- netip.MustParseAddr(peer)
	return g.connect(bind)
}

// upstream accepts the connection the proxy dialled to the backend.
func (g *pathRig) upstream() *net.TCPConn {
	g.t.Helper()
	return tcp(g.t, testkit.Accept(g.t, g.backend, testkit.Wait))
}

// relays checks that bytes pass between the client and the upstream in both
// directions.
func (g *pathRig) relays(client, up *net.TCPConn) {
	g.t.Helper()
	write(g.t, client, "ping")
	if got := read(g.t, up, 4); got != "ping" {
		g.t.Fatalf("the upstream read %q, want %q", got, "ping")
	}
	write(g.t, up, "pong")
	if got := read(g.t, client, 4); got != "pong" {
		g.t.Fatalf("the client read %q, want %q", got, "pong")
	}
}

// established connects on the plain listener and returns both ends of a
// connection that relays.
func (g *pathRig) established() (client, up *net.TCPConn) {
	g.t.Helper()
	client = g.connect(bindPlain)
	up = g.upstream()
	g.relays(client, up)
	return client, up
}

// reset checks that the proxy reset the client.
func (g *pathRig) reset(client *net.TCPConn) {
	g.t.Helper()
	if err := testkit.ExpectClosed(g.t, client, testkit.Wait); !IsReset(err) {
		g.t.Fatalf("the client saw %v, want a reset", err)
	}
}

// finClosed checks that the proxy closed c with a FIN.
func (g *pathRig) finClosed(c *net.TCPConn) {
	g.t.Helper()
	if err := testkit.ExpectClosed(g.t, c, testkit.Wait); err != io.EOF {
		g.t.Fatalf("the connection saw %v, want a clean end", err)
	}
}

// rejected checks the reject counters of a listener: exactly the given
// reasons, each with its count, and connections_total{rejected} as given.
func (g *pathRig) rejected(listener string, countedRejected float64, want map[model.RejectReason]float64) {
	g.t.Helper()
	for _, reason := range model.AllRejectReasons() {
		if got := g.rec.Counter(model.CounterConnectionRejects, listener, reason.String()); got != want[reason] {
			g.t.Errorf("connection_rejects_total{%s,%s} = %v, want %v", listener, reason, got, want[reason])
		}
	}
	if got := g.rec.Counter(model.CounterConnections, listener, "rejected"); got != countedRejected {
		g.t.Errorf("connections_total{%s,rejected} = %v, want %v", listener, got, countedRejected)
	}
	noViolations(g.t, g.rec)
}

// relayedCount returns connections_total{relayed} of a listener.
func (g *pathRig) relayedCount(listener string) float64 {
	return g.rec.Counter(model.CounterConnections, listener, "relayed")
}

// dialErrors returns dial_errors_total of a listener and reason.
func (g *pathRig) dialErrors(listener string, reason model.DialErrorReason) float64 {
	return g.rec.Counter(model.CounterDialErrors, listener, reason.String())
}

// awaitPeeks waits until n peek slots of a listener are taken. The slot is
// taken inside the connection path, which gives no other signal, so this
// polls the counter; it never assumes that a wait was long enough.
func (g *pathRig) awaitPeeks(listener string, n int64) {
	g.t.Helper()
	slots := g.h.peekSlots(model.ListenerName(listener))
	deadline := time.Now().Add(testkit.Wait)
	for slots.Load() != n {
		if time.Now().After(deadline) {
			g.t.Fatalf("%d peek slots of %s taken after %v, want %d", slots.Load(), listener, testkit.Wait, n)
		}
		time.Sleep(time.Millisecond)
	}
}

// awaitDial waits until a blackholed dial of the scripted dialer has begun
// and returns its spec.
func (g *pathRig) awaitDial() model.DialSpec {
	g.t.Helper()
	select {
	case spec := <-g.dialer.entered:
		return spec
	case <-time.After(testkit.Wait):
		g.t.Fatalf("no blackholed dial began within %v", testkit.Wait)
		return model.DialSpec{}
	}
}

// dialSlots returns the dial slots in use of a node.
func (g *pathRig) dialSlots(name string) int64 {
	return g.h.node(node(name)).slots.Load()
}

// awaitTimers waits until n timers or tickers are armed on the clock. Like
// awaitPeeks it polls: the half-close timer is armed inside the relay.
func (g *pathRig) awaitTimers(n int) {
	g.t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for g.clock.Pending() != n {
		if time.Now().After(deadline) {
			g.t.Fatalf("%d timers armed after %v, want %d", g.clock.Pending(), testkit.Wait, n)
		}
		time.Sleep(time.Millisecond)
	}
}

// hello returns a ClientHello for a server name; "" gives one without SNI.
func hello(t *testing.T, serverName string) []byte {
	t.Helper()
	cfg := &tls.Config{ServerName: serverName}
	if serverName == "" {
		// A client without a server name must skip verification to start.
		cfg.InsecureSkipVerify = true
	}
	return peekHelloFrom(t, cfg)
}
