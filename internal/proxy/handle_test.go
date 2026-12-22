package proxy

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log/slog"
	"math/big"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestNewHandlerRejectsMissingDependencies(t *testing.T) {
	g := newPathRig(t, nil)
	log, _ := newTestLog(slog.LevelDebug)
	full := HandlerOptions{
		Clock: g.clock, Recorder: g.rec, Logger: log, Limiter: model.NewLogLimiter(g.clock, time.Minute),
		Snapshots: g.snaps, Tables: g.store, Registry: g.reg, Relayer: newTestRelayer(t, g.clock, nil),
	}
	if h, err := NewHandler(full); err != nil || h == nil {
		t.Fatalf("NewHandler with the default dialer and hook: %v", err)
	}
	for name, change := range map[string]func(*HandlerOptions){
		"clock":     func(o *HandlerOptions) { o.Clock = nil },
		"recorder":  func(o *HandlerOptions) { o.Recorder = nil },
		"logger":    func(o *HandlerOptions) { o.Logger = nil },
		"limiter":   func(o *HandlerOptions) { o.Limiter = nil },
		"snapshots": func(o *HandlerOptions) { o.Snapshots = nil },
		"tables":    func(o *HandlerOptions) { o.Tables = nil },
		"registry":  func(o *HandlerOptions) { o.Registry = nil },
		"relayer":   func(o *HandlerOptions) { o.Relayer = nil },
	} {
		o := full
		change(&o)
		if h, err := NewHandler(o); err == nil || h != nil || !strings.Contains(err.Error(), "proxy: handler:") {
			t.Errorf("NewHandler without %s = %v, %v; want an error", name, h, err)
		}
	}
}

func TestRouteTablesCarryTheSettings(t *testing.T) {
	spec := plainListener("smf", bindPlain, 55555)
	spec.AllowSources = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	spec.PortOverride = map[model.NodeID]int{node("a"): 55443}
	listeners := []model.ListenerSpec{spec}
	tables, err := NewRouteTables(listeners, nil)
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	if got := tables.Settings(); got != (Settings{}) {
		t.Fatalf("settings of a new set = %+v, want none", got)
	}
	with := tables.WithSettings(defaultSettings())
	if got := with.Settings(); got != defaultSettings() {
		t.Fatalf("Settings = %+v, want the settings given", got)
	}
	if got := tables.Settings(); got != (Settings{}) {
		t.Fatalf("WithSettings changed the set it was called on: %+v", got)
	}
	// Nothing of the caller's listeners is kept.
	listeners[0].AllowSources[0] = netip.MustParsePrefix("0.0.0.0/0")
	listeners[0].PortOverride[node("a")] = 1
	table, _ := with.ForBind(bindPlain)
	if got := table.spec.AllowSources[0].String(); got != "192.0.2.0/24" {
		t.Fatalf("the table's allow-list follows the caller's slice: %s", got)
	}
	if got := table.spec.PortFor(node("a")); got != 55443 {
		t.Fatalf("the table's port override follows the caller's map: %d", got)
	}
}

func TestRefuseOutcomeResetsForEveryRefusalReason(t *testing.T) {
	g := newPathRig(t, nil)
	want := map[model.RejectReason]float64{}
	for _, reason := range model.AllRefusalReasons() {
		g.publish(time.Time{}, model.RefuseOutcome(reason))
		g.reset(g.connect(bindPlain))
		want[reason.Reject()] = 1
	}
	g.rejected("smf", float64(len(model.AllRefusalReasons())), want)
	if n := len(g.dialer.dials()); n != 0 {
		t.Fatalf("%d dials for refused connections, want none", n)
	}
	if got := g.relayedCount("smf"); got != 0 {
		t.Fatalf("connections_total{relayed} = %v, want 0", got)
	}
	if got := g.log.String(); !strings.Contains(got, "reason=none-active") || !strings.Contains(got, "route=main") {
		t.Fatalf("the reject lines lack the reason or the route: %q", got)
	}
}

func TestRefuseWithAReasonOutsideTheListCountsAsSignalLost(t *testing.T) {
	g := newPathRig(t, nil)
	g.publish(time.Time{}, model.RefuseOutcome("bogus"))
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectSignalLost: 1})
}

func TestStartingBeforeTheFirstPublish(t *testing.T) {
	g := newPathRig(t, nil)
	g.snaps.Set(model.NewInitialSnapshot(model.RouteIDs(g.cfg.listeners)))
	// Far past any backstop: the initial snapshot has no valid_until, so none
	// is applied and the reason stays `starting`, not `signal-lost`.
	g.clock.Advance(24 * time.Hour)
	g.reset(g.connect(bindPlain))
	c := g.connect(bindSNI)
	write(t, c, string(hello(t, hostSNI)))
	g.reset(c)
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectStarting: 1})
	g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectStarting: 1})
	if n := len(g.dialer.dials()); n != 0 {
		t.Fatalf("%d dials before the first publish, want none", n)
	}
}

// nilSnapshots is a snapshot source that breaks its contract and returns
// nil.
type nilSnapshots struct{}

func (nilSnapshots) Snapshot() *model.Snapshot { return nil }

func TestMissingSnapshotIsStarting(t *testing.T) {
	g := newPathRig(t, nil)
	g.h.snapshots = nilSnapshots{}
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectStarting: 1})
	for _, st := range g.h.ListenerStatuses() {
		for _, r := range st.Routes {
			if r.Outcome.IsDial() || r.Outcome.Reason != model.ReasonStarting {
				t.Fatalf("route %s shows %+v without a snapshot, want Refuse(starting)", r.ID, r.Outcome)
			}
		}
	}
}

func TestR24PeekOutlastsAHoldDeadline(t *testing.T) {
	g := newPathRig(t, nil)
	until := g.clock.Now().Add(3 * time.Second)
	g.publish(time.Time{}, model.DialOutcome(node("a"), until, model.ReasonSignalLost).WithHold())
	c := g.connect(bindSNI)
	g.awaitPeeks("tls", 1)
	// The hold ends while the client is still sending its hello. The snapshot
	// is read after the peek, so the route resets (R24).
	g.clock.Advance(4 * time.Second)
	write(t, c, string(hello(t, hostSNI)))
	g.reset(c)
	g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectSignalLost: 1})
	if got := g.rec.Counter(model.CounterSNIPeek, "tls", "matched"); got != 1 {
		t.Fatalf("sni_peek_total{matched} = %v, want 1", got)
	}
	if n := len(g.dialer.dials()); n != 0 {
		t.Fatalf("%d dials past the hold deadline, want none", n)
	}
}

func TestR24SnapshotIsReadAfterThePeek(t *testing.T) {
	t.Run("a Dial replaced by a Refuse resets", func(t *testing.T) {
		g := newPathRig(t, nil)
		h := hello(t, hostSNI)
		c := g.connect(bindSNI)
		write(t, c, string(h[:10]))
		g.awaitPeeks("tls", 1)
		// The outcome changes while the client is mid-hello: the connection
		// gets the one in force when its hello is complete (R24, 4.9).
		g.publish(time.Time{}, model.RefuseOutcome(model.ReasonHAConflict))
		write(t, c, string(h[10:]))
		g.reset(c)
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectHAConflict: 1})
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials for a route that refuses since the peek began, want none", n)
		}
		if got := g.relayedCount("tls"); got != 0 {
			t.Fatalf("connections_total{relayed} = %v, want 0", got)
		}
	})
	t.Run("a Refuse replaced by a Dial relays", func(t *testing.T) {
		g := newPathRig(t, nil)
		g.publish(time.Time{}, model.RefuseOutcome(model.ReasonHAConflict))
		h := hello(t, hostSNI)
		c := g.connect(bindSNI)
		write(t, c, string(h[:10]))
		g.awaitPeeks("tls", 1)
		g.publish(time.Time{}, model.DialOutcome(node("a"), time.Time{}, ""))
		write(t, c, string(h[10:]))
		up := g.upstream()
		if got := read(t, up, len(h)); got != string(h) {
			t.Fatal("the upstream did not get the peeked hello unchanged")
		}
		g.relays(c, up)
		g.rejected("tls", 0, nil)
		if got := g.relayedCount("tls"); got != 1 {
			t.Fatalf("connections_total{relayed} = %v, want 1", got)
		}
	})
}

// TestE52RouteAndOutcomeAreOfOneSelection: around a reload commit a
// connection can hold the route table of one configuration and the snapshot
// of the other. Route ids are positions for the SNI routes and fixed for a
// plain listener, so the same id can select another VPN: such a connection is
// reset with starting, never dialled to the other route's node (design 7).
func TestE52RouteAndOutcomeAreOfOneSelection(t *testing.T) {
	dial := func(name string) model.RouteOutcome { return model.DialOutcome(node(name), time.Time{}, "") }
	nodes := []model.NodeView{nodeView("a", "127.0.0.1"), nodeView("b", "127.0.0.1")}
	sni := func(port int, routes ...model.RouteSpec) model.ListenerSpec {
		l := sniListener("tls", bindSNI, port, 30*time.Second)
		l.Routes = routes
		return l
	}
	t.Run("a reload during the peek puts a route above", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, port int) {
			c.nodes = nodes
			c.listeners = []model.ListenerSpec{sni(port, model.RouteSpec{Name: "sni-0", Host: hostSNI, VPN: "orders"})}
		})
		c := g.connect(bindSNI)
		g.awaitPeeks("tls", 1)
		// The old table gives the client tls/sni-0, which is billing now.
		g.swap(sni(backendPort(g.backend),
			model.RouteSpec{Name: "sni-0", Host: "billing.example.com", VPN: "billing"},
			model.RouteSpec{Name: "sni-1", Host: hostSNI, VPN: "orders"}))
		g.publish(time.Time{}, dial("b"), dial("a"))
		write(t, c, string(hello(t, hostSNI)))
		g.reset(c)
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectStarting: 1})
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials for a connection whose route moved during its peek, want none", n)
		}
		// The client comes again and is routed by the new configuration.
		h := hello(t, hostSNI)
		again := g.connect(bindSNI)
		write(t, again, string(h))
		up := g.upstream()
		if got := read(t, up, len(h)); got != string(h) {
			t.Fatal("the upstream did not get the peeked hello unchanged")
		}
		g.relays(again, up)
	})
	t.Run("new tables beside the old snapshot", func(t *testing.T) {
		plain := func(port int, vpn model.VPNName) model.ListenerSpec {
			l := plainListener("smf", bindPlain, port)
			l.Routes[0].VPN = vpn
			return l
		}
		g := newPathRig(t, func(c *pathConfig, port int) {
			c.nodes = nodes
			c.listeners = []model.ListenerSpec{plain(port, "orders")}
		})
		status := func() model.RouteOutcome { return g.h.ListenerStatuses()[0].Routes[0].Outcome }
		if o := status(); !o.IsDial() {
			t.Fatalf("outcome before the reload = %+v, want the Dial", o)
		}
		g.swap(plain(backendPort(g.backend), "billing"))
		g.reset(g.connect(bindPlain))
		g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectStarting: 1})
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials on the snapshot of the old configuration, want none", n)
		}
		// /status shows what the connection got.
		if o := status(); o != model.RefuseOutcome(model.ReasonStarting) {
			t.Fatalf("outcome beside the old snapshot = %+v, want Refuse(starting)", o)
		}
		g.publish(time.Time{}, dial("b"))
		if o := status(); !o.IsDial() || o.Node != node("b") {
			t.Fatalf("outcome of the new snapshot = %+v, want Dial(dc1/b)", o)
		}
		g.relays(g.connect(bindPlain), g.upstream())
	})
}

// TestE52ADialOfAChangedNodeIsRefused: a reload can change a node's identity
// while its routes select the same. The tables give the backend port and the
// snapshot the addresses, so around the commit a Dial of such a node would mix
// the two configurations: the connection is reset with starting.
func TestE52ADialOfAChangedNodeIsRefused(t *testing.T) {
	dialA := model.DialOutcome(node("a"), time.Time{}, "")
	nodeA := func(host, probeHost string) []model.NodeView {
		v := nodeView("a", "127.0.0.1")
		v.Spec.Host, v.Spec.ProbeHost = host, probeHost
		return []model.NodeView{v}
	}
	refused := func(g *pathRig, c *net.TCPConn, listener string) {
		t.Helper()
		g.reset(c)
		g.rejected(listener, 1, map[model.RejectReason]float64{model.RejectStarting: 1})
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials across two configurations of the node, want none", n)
		}
	}
	t.Run("a reload during the peek moves the node and its port override", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, port int) {
			c.nodes = nodeA("old.example.test", "")
			l := sniListener("tls", bindSNI, port, 30*time.Second)
			l.PortOverride = map[model.NodeID]int{node("a"): 1}
			c.listeners = []model.ListenerSpec{l}
		})
		c := g.connect(bindSNI)
		g.awaitPeeks("tls", 1)
		g.cfg.nodes = nodeA("new.example.test", "")
		g.swap(sniListener("tls", bindSNI, backendPort(g.backend), 30*time.Second))
		g.publish(time.Time{}, dialA)
		write(t, c, string(hello(t, hostSNI)))
		refused(g, c, "tls")
		// The client comes again and is routed by the new configuration.
		h := hello(t, hostSNI)
		again := g.connect(bindSNI)
		write(t, again, string(h))
		up := g.upstream()
		if got := read(t, up, len(h)); got != string(h) {
			t.Fatal("the upstream did not get the peeked hello unchanged")
		}
		g.relays(again, up)
	})
	for _, tc := range []struct {
		name        string
		host, probe string
	}{
		{"new tables beside the old snapshot", "new.example.test", "probe-a.example.test"},
		{"only the probe host differs on a shared data host", "data.example.test", "probe-b.example.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldHost := "old.example.test"
			if tc.host == "data.example.test" {
				oldHost = tc.host
			}
			g := newPathRig(t, func(c *pathConfig, port int) {
				c.nodes = nodeA(oldHost, "probe-a.example.test")
				c.listeners = []model.ListenerSpec{plainListener("smf", bindPlain, port)}
			})
			status := func() model.RouteOutcome { return g.h.ListenerStatuses()[0].Routes[0].Outcome }
			g.cfg.nodes = nodeA(tc.host, tc.probe)
			g.swap(plainListener("smf", bindPlain, backendPort(g.backend)))
			refused(g, g.connect(bindPlain), "smf")
			// /status shows what the connection got.
			if o := status(); o != model.RefuseOutcome(model.ReasonStarting) {
				t.Fatalf("outcome beside the old snapshot = %+v, want Refuse(starting)", o)
			}
			g.publish(time.Time{}, dialA)
			if o := status(); !o.IsDial() || o.Node != node("a") {
				t.Fatalf("outcome of the new snapshot = %+v, want Dial(dc1/a)", o)
			}
			g.relays(g.connect(bindPlain), g.upstream())
		})
	}
	t.Run("a node the tables do not know", func(t *testing.T) {
		g := newPathRig(t, nil)
		g.publish(time.Time{}, model.DialOutcome(node("ghost"), time.Time{}, ""))
		refused(g, g.connect(bindPlain), "smf")
	})
}

func TestR24ExpiredHoldResets(t *testing.T) {
	g := newPathRig(t, nil)
	until := g.clock.Now().Add(3 * time.Second)
	g.publish(time.Time{}, model.DialOutcome(node("a"), until, model.ReasonSignalLost).WithHold())
	// Inside the hold the held target still takes connections.
	client, up := g.established()
	// No new snapshot; the clock reaches the end of the hold. The deadline
	// applies from the deadline itself (R14).
	g.clock.Advance(3 * time.Second)
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectSignalLost: 1})
	// The established connection is left alone (R25).
	g.relays(client, up)
}

func TestR24KeptReadingEndedResets(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause model.RefusalReason
		want  model.RejectReason
	}{
		{"kept reading", "", model.RejectSignalLost},
		{"ha conflict hold", model.ReasonHAConflict, model.RejectHAConflict},
		{"dr conflict hold", model.ReasonDRConflict, model.RejectDRConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newPathRig(t, nil)
			end := g.clock.Now().Add(24 * time.Second)
			// A Dial outcome that rests on a deadline, and no new snapshot.
			g.publish(time.Time{}, model.DialOutcome(node("a"), end, tc.cause))
			g.clock.Advance(24*time.Second - time.Nanosecond)
			client, up := g.established()
			g.clock.Advance(time.Nanosecond)
			g.reset(g.connect(bindPlain))
			g.rejected("smf", 1, map[model.RejectReason]float64{tc.want: 1})
			g.relays(client, up)
		})
	}
}

func TestR28SnapshotPastValidUntilResets(t *testing.T) {
	g := newPathRig(t, nil)
	validUntil := g.clock.Now().Add(15 * time.Second)
	g.publish(validUntil, model.DialOutcome(node("a"), time.Time{}, ""))
	// At valid_until itself the snapshot still holds; it is past it only
	// strictly after (R28).
	g.clock.Advance(15 * time.Second)
	client, up := g.established()
	g.clock.Advance(time.Nanosecond)
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectSignalLost: 1})
	g.relays(client, up)
}

func TestR25RefusalNeverClosesAnEstablishedConnection(t *testing.T) {
	g := newPathRig(t, nil)
	client, up := g.established()
	g.publish(g.clock.Now().Add(15*time.Second), model.RefuseOutcome(model.ReasonHAConflict))
	g.reset(g.connect(bindPlain))
	g.relays(client, up)
	// Also long after every deadline and backstop.
	g.clock.Advance(24 * time.Hour)
	g.reset(g.connect(bindPlain))
	g.relays(client, up)
	g.rejected("smf", 2, map[model.RejectReason]float64{model.RejectHAConflict: 1, model.RejectSignalLost: 1})
}

// testCertificate returns a self-signed server certificate for host and the
// pool that trusts it.
func testCertificate(t *testing.T, host string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: host},
		DNSNames:              []string{host},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

func TestTLSHandshakeThroughTheProxy(t *testing.T) {
	g := newPathRig(t, nil)
	cert, pool := testCertificate(t, hostSNI)
	c := g.connect(bindSNI)
	if err := c.SetDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	client := tls.Client(c, &tls.Config{ServerName: hostSNI, RootCAs: pool})
	shaken := make(chan error, 1)
	go func() { shaken <- client.Handshake() }()

	// The backend, not the proxy, holds the certificate and ends the TLS
	// session: the proxy only replays the hello it peeked.
	up := g.upstream()
	if err := up.SetDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	server := tls.Server(up, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err := server.Handshake(); err != nil {
		t.Fatalf("backend handshake: %v", err)
	}
	if err := <-shaken; err != nil {
		t.Fatalf("client handshake through the proxy: %v", err)
	}
	if got := server.ConnectionState().ServerName; got != hostSNI {
		t.Fatalf("the backend saw the server name %q, want %q", got, hostSNI)
	}
	if _, err := client.Write([]byte("ping")); err != nil {
		t.Fatalf("client write: %v", err)
	}
	buf := make([]byte, 4)
	if _, err := server.Read(buf); err != nil || string(buf) != "ping" {
		t.Fatalf("backend read %q, %v; want ping", buf, err)
	}
	if _, err := server.Write([]byte("pong")); err != nil {
		t.Fatalf("backend write: %v", err)
	}
	if _, err := client.Read(buf); err != nil || string(buf) != "pong" {
		t.Fatalf("client read %q, %v; want pong", buf, err)
	}
	if got := g.relayedCount("tls"); got != 1 {
		t.Fatalf("connections_total{tls,relayed} = %v, want 1", got)
	}
	if got := g.rec.Counter(model.CounterSNIPeek, "tls", "matched"); got != 1 {
		t.Fatalf("sni_peek_total{matched} = %v, want 1", got)
	}
	noViolations(t, g.rec)
}

func TestIdleLongerThanPeekTimeoutStillRelays(t *testing.T) {
	const peekTimeout = 200 * time.Millisecond
	g := newPathRig(t, func(c *pathConfig, port int) {
		c.listeners = []model.ListenerSpec{sniListener("tls", bindSNI, port, peekTimeout)}
	})
	c := g.connect(bindSNI)
	h := hello(t, hostSNI)
	write(t, c, string(h))
	up := g.upstream()
	if got := read(t, up, len(h)); got != string(h) {
		t.Fatal("the upstream did not get the peeked hello unchanged")
	}
	// A real wait, longer than peek_timeout: the read deadline of the peek is
	// a socket deadline and must be gone, or the idle connection is cut.
	time.Sleep(peekTimeout + 50*time.Millisecond)
	g.relays(c, up)
}

func TestSNIRejectsAndTheServerNameStaysOutOfTheLabels(t *testing.T) {
	g := newPathRig(t, nil)
	const unknown = "unknown-name.example.net"
	for _, first := range []string{
		"GET / HTTP/1.1\r\nHost: " + hostSNI + "\r\n\r\n",
		string(hello(t, "")),
		string(hello(t, unknown)),
	} {
		c := g.connect(bindSNI)
		write(t, c, first)
		g.reset(c)
	}
	c := g.connect(bindSNI)
	write(t, c, string(hello(t, hostSNI)))
	up := g.upstream()
	_ = read(t, up, len(hello(t, hostSNI)))
	g.relays(c, up)
	g.rejected("tls", 3, map[model.RejectReason]float64{
		model.RejectNotTLS: 1, model.RejectNoSNI: 1, model.RejectUnknownSNI: 1,
	})
	for result, want := range map[string]float64{"not-tls": 1, "no-sni": 1, "unknown-sni": 1, "matched": 1, "timeout": 0} {
		if got := g.rec.Counter(model.CounterSNIPeek, "tls", result); got != want {
			t.Errorf("sni_peek_total{%s} = %v, want %v", result, got, want)
		}
	}
	// The server name is client input: a quoted log attribute, never a label.
	for _, call := range g.rec.Calls() {
		for _, l := range call.Labels {
			if strings.Contains(l, "example") {
				t.Fatalf("a server name reached a metric label: %+v", call)
			}
		}
	}
	if got := g.log.String(); !strings.Contains(got, unknown) || !strings.Contains(got, "sni=") {
		t.Fatalf("the reject line of the unknown name lacks the sni attribute: %q", got)
	}
}

func TestPeekTimeoutAndHandshakeTimeout(t *testing.T) {
	// Both waits are socket deadlines, so each case waits 50 ms of real time.
	const short = 50 * time.Millisecond
	t.Run("peek_timeout is the earlier one", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, port int) {
			c.listeners = []model.ListenerSpec{sniListener("tls", bindSNI, port, short)}
		})
		g.reset(g.connect(bindSNI))
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectPeekTimeout: 1})
		if got := g.rec.Counter(model.CounterSNIPeek, "tls", "timeout"); got != 1 {
			t.Fatalf("sni_peek_total{timeout} = %v, want 1", got)
		}
	})
	t.Run("the handshake deadline is the earlier one", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) {
			c.settings.Limits.HandshakeTimeout = short
		})
		g.reset(g.connect(bindSNI))
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectHandshakeTimeout: 1})
		if got := g.rec.Counter(model.CounterSNIPeek, "tls", "timeout"); got != 1 {
			t.Fatalf("sni_peek_total{timeout} = %v, want 1", got)
		}
	})
	t.Run("the handshake deadline passes during the peek", func(t *testing.T) {
		g := newPathRig(t, nil)
		c := g.connect(bindSNI)
		g.awaitPeeks("tls", 1)
		// The clock, which decides, is past the deadline when the hello is
		// complete; the socket deadline has not fired.
		g.clock.Advance(2 * time.Minute)
		write(t, c, string(hello(t, hostSNI)))
		g.reset(c)
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectHandshakeTimeout: 1})
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials past the handshake deadline, want none", n)
		}
	})
}

func TestEveryCapResetsAndCounts(t *testing.T) {
	t.Run("cap-global", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) { c.settings.Limits.MaxConnections = 1 })
		client, up := g.established()
		g.reset(g.connect(bindPlain))
		g.reset(g.connect(bindSNI))
		g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectCapGlobal: 1})
		g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectCapGlobal: 1})
		g.relays(client, up)
		if got := g.log.String(); !strings.Contains(got, "level=WARN") || !strings.Contains(got, "reason=cap-global") {
			t.Fatalf("a reset by a cap is not logged at WARN: %q", got)
		}
	})
	t.Run("cap-listener", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) { c.listeners[0].MaxConnections = 1 })
		client, up := g.established()
		g.reset(g.connect(bindPlain))
		g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectCapListener: 1})
		g.relays(client, up)
		// The other listener has no cap of its own.
		c := g.connect(bindSNI)
		write(t, c, string(hello(t, hostSNI)))
		_ = g.upstream()
		g.rejected("tls", 0, nil)
	})
	t.Run("cap-source", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) {
			c.settings.Limits.MaxPerSource = 1
			c.hook = true
		})
		c := g.connectFrom(bindPlain, "192.0.2.10")
		g.relays(c, g.upstream())
		// The IPv4-mapped form of the same address is the same source.
		g.reset(g.connectFrom(bindPlain, "::ffff:192.0.2.10"))
		g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectCapSource: 1})
		other := g.connectFrom(bindPlain, "192.0.2.11")
		g.relays(other, g.upstream())
	})
}

func TestSlowSendersOnOneListenerLeaveAnotherAccepting(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, port int) {
		c.listeners = []model.ListenerSpec{
			sniListener("tls", bindSNI, port, 30*time.Second),
			sniListener("web", bindOther, port, 30*time.Second),
		}
		c.settings.Limits.MaxPeeks = 2
	})
	// Two slow senders hold both peek slots of `tls`: one sends nothing, the
	// other only the start of its hello.
	h := hello(t, hostSNI)
	slow1, slow2 := g.connect(bindSNI), g.connect(bindSNI)
	write(t, slow2, string(h[:10]))
	g.awaitPeeks("tls", 2)
	g.reset(g.connect(bindSNI))
	g.rejected("tls", 1, map[model.RejectReason]float64{model.RejectPeekSlots: 1})
	g.awaitPeeks("tls", 2)

	// The slots are per listener: `web` still peeks and relays.
	c := g.connect(bindOther)
	write(t, c, string(h))
	up := g.upstream()
	_ = read(t, up, len(h))
	g.relays(c, up)
	g.rejected("web", 0, nil)

	// A slot is free again once its peek ends.
	write(t, slow1, string(h))
	_ = read(t, g.upstream(), len(h))
	g.awaitPeeks("tls", 1)
	write(t, slow2, string(h[10:]))
	_ = read(t, g.upstream(), len(h))
	g.awaitPeeks("tls", 0)
}

func TestBlackholedNodeDoesNotDelayAnotherNode(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, port int) {
		c.listeners = []model.ListenerSpec{
			plainListener("smf", bindPlain, port),
			plainListener("dark", bindOther, port),
		}
		c.nodes = append(c.nodes, nodeView("b", "192.0.2.99"))
		c.settings.Limits.MaxDialsPerNode = 1
	})
	hole := netip.MustParseAddr("192.0.2.99")
	g.dialer.set(func(d *scriptDialer) {
		d.hole = func(spec model.DialSpec) bool { return spec.Addr.Addr() == hole }
	})
	g.publish(time.Time{}, model.DialOutcome(node("a"), time.Time{}, ""), model.DialOutcome(node("b"), time.Time{}, ""))

	// The dial to node b hangs and holds the node's only dial slot.
	hung := g.connect(bindOther)
	select {
	case <-g.dialer.entered:
	case <-time.After(testkit.Wait):
		t.Fatalf("the dial to the blackholed node did not start within %v", testkit.Wait)
	}
	g.reset(g.connect(bindOther))
	g.rejected("dark", 1, map[model.RejectReason]float64{model.RejectDialSlots: 1})

	// Node a has its own slots: its connections are not delayed.
	client, up := g.established()
	g.relays(client, up)
	g.rejected("smf", 0, nil)

	// The hung dial ends as a timeout of the dial.
	close(g.dialer.release)
	g.reset(hung)
	g.rejected("dark", 2, map[model.RejectReason]float64{model.RejectDialSlots: 1, model.RejectDialFailed: 1})
	if got := g.dialErrors("dark", model.DialTimeout); got != 1 {
		t.Fatalf("dial_errors_total{dark,timeout} = %v, want 1", got)
	}
}

func TestConnectionWhoseBindLeftTheConfigurationIsReset(t *testing.T) {
	g := newPathRig(t, nil)
	g.reset(g.connect("203.0.113.1:55555"))
	g.wait()
	if calls := g.rec.Calls(); len(calls) != 0 {
		t.Fatalf("metrics recorded for a connection without a listener: %+v", calls)
	}
	if got := g.log.String(); !strings.Contains(got, "bind=203.0.113.1:55555") {
		t.Fatalf("the reset is not logged with its bind: %q", got)
	}
}

func TestShutdownStopDuringTheHandshake(t *testing.T) {
	t.Run("before the dial", func(t *testing.T) {
		g := newPathRig(t, nil)
		// The close of the rest has begun: an admitted connection is stopped
		// at once (design 8 step 5).
		g.reg.CloseAll(0)
		g.finClosed(g.connect(bindPlain))
		// Also on an SNI listener, without a wait for the hello.
		g.finClosed(g.connect(bindSNI))
		g.wait()
		g.rejected("smf", 0, nil)
		g.rejected("tls", 0, nil)
		if got := g.relayedCount("smf"); got != 0 {
			t.Fatalf("connections_total{relayed} = %v, want 0", got)
		}
		if n := len(g.dialer.dials()); n != 0 {
			t.Fatalf("%d dials for a stopped connection, want none", n)
		}
		if got := g.log.String(); !strings.Contains(got, "closed by shutdown during the handshake") {
			t.Fatalf("the stop is not logged: %q", got)
		}
	})
	t.Run("during the peek", func(t *testing.T) {
		// peek_timeout is 30 s, far beyond the wait of this test. The stop
		// can land before or after the peek sets its own deadline: the peek
		// sets it through the Stopper, which keeps the stop's deadline in
		// both orders, so the peek ends at once (E60).
		g := newPathRig(t, nil)
		c := g.connect(bindSNI)
		g.awaitPeeks("tls", 1)
		// The stop ends the peek through the read deadline; the connection
		// is closed, not counted as a peek timeout.
		g.reg.CloseAll(0)
		g.finClosed(c)
		g.wait()
		g.rejected("tls", 0, nil)
		if got := g.rec.Counter(model.CounterSNIPeek, "tls", "timeout"); got != 0 {
			t.Fatalf("sni_peek_total{timeout} = %v for a stopped peek, want 0", got)
		}
		if got := g.h.peekSlots("tls").Load(); got != 0 {
			t.Fatalf("%d peek slots taken after the stop, want 0", got)
		}
	})
	t.Run("while the client is mid-hello", func(t *testing.T) {
		g := newPathRig(t, nil)
		c := g.connect(bindSNI)
		write(t, c, string(hello(t, hostSNI)[:10]))
		g.awaitPeeks("tls", 1)
		g.reg.CloseAll(0)
		// Well before peek_timeout (30 s). When the stop cut the peek before
		// it read the start of the hello, the proxy closes with those bytes
		// unread and the client sees a reset instead of the FIN (F-L28), so
		// only the end of the connection is checked.
		_ = testkit.ExpectClosed(t, c, testkit.Wait)
		g.wait()
		g.rejected("tls", 0, nil)
		for _, result := range []string{"timeout", "not-tls", "matched"} {
			if got := g.rec.Counter(model.CounterSNIPeek, "tls", result); got != 0 {
				t.Fatalf("sni_peek_total{%s} = %v for a stopped peek, want 0", result, got)
			}
		}
		if got := g.h.peekSlots("tls").Load(); got != 0 {
			t.Fatalf("%d peek slots taken after the stop, want 0", got)
		}
		if got := g.reg.OpenTotal(); got != 0 {
			t.Fatalf("%d connections open after the stop, want 0", got)
		}
	})
	t.Run("during a dial that never completes", func(t *testing.T) {
		g := newPathRig(t, nil)
		g.dialer.set(func(d *scriptDialer) {
			d.hole = func(model.DialSpec) bool { return true }
		})
		c := g.connect(bindPlain)
		g.awaitDial()
		// Nothing releases the blackholed dial and its timeouts are far away
		// (dial_timeout 5 s on a dialer that ignores it, handshake_timeout
		// 1 min): only the stop's cancel ends it (E60).
		g.reg.CloseAll(0)
		g.finClosed(c)
		g.wait()
		// A stopped connection, not a failed dial (E58).
		g.rejected("smf", 0, nil)
		for _, reason := range model.AllDialErrorReasons() {
			if got := g.dialErrors("smf", reason); got != 0 {
				t.Fatalf("dial_errors_total{%s} = %v for a dial the stop cancelled, want 0", reason, got)
			}
		}
		if got := g.relayedCount("smf"); got != 0 {
			t.Fatalf("connections_total{relayed} = %v, want 0", got)
		}
		if got := g.reg.OpenTotal(); got != 0 {
			t.Fatalf("%d connections open after the stop, want 0", got)
		}
		if got := g.dialSlots("a"); got != 0 {
			t.Fatalf("%d dial slots taken after the stop, want 0", got)
		}
		if got := g.log.String(); !strings.Contains(got, "closed by shutdown during the handshake") {
			t.Fatalf("the stop is not logged: %q", got)
		}
	})
	t.Run("between the dial and the relay", func(t *testing.T) {
		g := newPathRig(t, nil)
		// The stop lands when the dial has connected: the cancel of the dial
		// has nothing left to end, and the new leg is stopped with the other.
		g.dialer.set(func(d *scriptDialer) {
			d.dialled = func() { g.reg.CloseAll(0) }
		})
		c := g.connect(bindPlain)
		g.finClosed(g.upstream())
		g.finClosed(c)
		g.wait()
		g.rejected("smf", 0, nil)
		if got := g.relayedCount("smf"); got != 0 {
			t.Fatalf("connections_total{relayed} = %v, want 0", got)
		}
		if got := g.reg.OpenTotal(); got != 0 {
			t.Fatalf("%d connections open after the stop, want 0", got)
		}
	})
}

func TestSocketOptionFailuresAreLoggedAndThePathGoesOn(t *testing.T) {
	t.Run("client leg", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) { c.hook = true })
		// The hook closes the proxy's end, so no option can be set on it.
		g.h.peer = func(c net.Conn) netip.Addr {
			_ = c.Close()
			return netip.MustParseAddr("192.0.2.10")
		}
		g.finClosed(g.connect(bindPlain))
		g.finClosed(g.connect(bindPlain))
		g.wait()
		if got := g.log.String(); !strings.Contains(got, "level=WARN") || !strings.Contains(got, "leg=client") {
			t.Fatalf("the failure on the client leg is not logged: %q", got)
		}
		// The line is rate-limited per listener and leg.
		if n := strings.Count(g.log.String(), "socket options not set"); n != 1 {
			t.Fatalf("%d lines for two failures on one leg, want 1", n)
		}
	})
	t.Run("upstream leg", func(t *testing.T) {
		g := newPathRig(t, nil)
		g.dialer.set(func(d *scriptDialer) { d.closeDialled = true })
		g.finClosed(g.connect(bindPlain))
		g.wait()
		if got := g.log.String(); !strings.Contains(got, "socket options not set") || !strings.Contains(got, "leg=upstream") {
			t.Fatalf("the failure on the upstream leg is not logged: %q", got)
		}
		if got := g.reg.OpenTotal(); got != 0 {
			t.Fatalf("%d connections open after the close, want 0", got)
		}
	})
}

func TestCloseCountsBytesAndLogs(t *testing.T) {
	t.Run("log.connections all", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) {
			c.settings.LogConnections = model.LogConnectionsAll
			c.level = slog.LevelInfo
		})
		c := g.connect(bindSNI)
		h := hello(t, hostSNI)
		write(t, c, string(h))
		up := g.upstream()
		_ = read(t, up, len(h))
		g.relays(c, up)
		closeWrite(t, c)
		g.finClosed(up)
		_ = up.Close()
		g.wait()
		// The peeked bytes count as relayed to the upstream (E56).
		if got := g.rec.Counter(model.CounterClosedConnectionBytes, "tls", "to-upstream"); got != float64(len(h)+4) {
			t.Fatalf("closed_connection_bytes_total{to-upstream} = %v, want %d", got, len(h)+4)
		}
		if got := g.rec.Counter(model.CounterClosedConnectionBytes, "tls", "to-client"); got != 4 {
			t.Fatalf("closed_connection_bytes_total{to-client} = %v, want 4", got)
		}
		noViolations(t, g.rec)
		lines := g.log.lines()
		if len(lines) != 1 {
			t.Fatalf("log lines = %q, want the one close line", lines)
		}
		for _, want := range []string{"level=INFO", `msg="connection closed"`, "component=proxy", "listener=tls",
			"route=orders", "node=dc1/a", "upstream_local=127.0.0.1:", "duration=", "bytes_to_client=4",
			"reason=client-closed", "sni=", "client=127.0.0.1:"} {
			if !strings.Contains(lines[0], want) {
				t.Errorf("close line %q lacks %q", lines[0], want)
			}
		}
		if got := g.reg.OpenTotal(); got != 0 {
			t.Fatalf("%d connections open after the close, want 0", got)
		}
	})
	t.Run("log.connections errors", func(t *testing.T) {
		g := newPathRig(t, func(c *pathConfig, _ int) {
			c.settings.LogConnections = model.LogConnectionsErrors
			c.level = slog.LevelInfo
		})
		// A clean close is not an error: no line.
		client, up := g.established()
		closeWrite(t, client)
		g.finClosed(up)
		_ = up.Close()
		g.wait()
		if lines := g.log.lines(); len(lines) != 0 {
			t.Fatalf("a clean close was logged under `errors`: %q", lines)
		}
		// A reset is, and the line is rate-limited per listener and reason.
		for i := 0; i < 2; i++ {
			client, up := g.established()
			abort(t, client)
			_ = testkit.ExpectClosed(t, up, testkit.Wait)
			g.wait()
		}
		lines := g.log.lines()
		if len(lines) != 1 {
			t.Fatalf("log lines = %q, want one rate-limited close line for two resets", lines)
		}
		for _, want := range []string{"level=INFO", "reason=reset", "error="} {
			if !strings.Contains(lines[0], want) {
				t.Errorf("close line %q lacks %q", lines[0], want)
			}
		}
	})
}

func TestCloseFailed(t *testing.T) {
	failed := map[CloseReason]bool{CloseReset: true, CloseError: true, CloseHalfCloseTimeout: true, ClosePrefaceFailed: true}
	for _, r := range AllCloseReasons() {
		if got := closeFailed(r); got != failed[r] {
			t.Errorf("closeFailed(%s) = %v, want %v", r, got, failed[r])
		}
	}
}

func TestConcurrentConnectionsEachRelayAndRelease(t *testing.T) {
	const n = 16
	// Every dial can be under way at once: with fewer slots than connections
	// a slow machine would see one refused with dial-slots.
	g := newPathRig(t, func(c *pathConfig, _ int) { c.settings.Limits.MaxDialsPerNode = n })
	clients := make([]*net.TCPConn, n)
	for i := range clients {
		clients[i] = g.connect(bindPlain)
	}
	ups := make([]*net.TCPConn, n)
	for i := range ups {
		ups[i] = g.upstream()
	}
	// Each client sends its own byte; every upstream leg gets one of them.
	for i, c := range clients {
		write(t, c, string(rune('a'+i)))
	}
	seen := map[string]bool{}
	for _, u := range ups {
		seen[read(t, u, 1)] = true
	}
	if len(seen) != n {
		t.Fatalf("%d different bytes reached the upstream legs, want %d", len(seen), n)
	}
	if got := g.relayedCount("smf"); got != n {
		t.Fatalf("connections_total{relayed} = %v, want %d", got, n)
	}
	if got := g.reg.Open("smf"); got != n {
		t.Fatalf("%d connections open, want %d", got, n)
	}
	for i := range clients {
		_ = clients[i].Close()
		_ = ups[i].Close()
	}
	g.wait()
	if got := g.reg.OpenTotal(); got != 0 {
		t.Fatalf("%d connections open after every close, want 0", got)
	}
	if got := g.rec.Counter(model.CounterClosedConnectionBytes, "smf", "to-upstream"); got != n {
		t.Fatalf("closed_connection_bytes_total{to-upstream} = %v, want %d", got, n)
	}
	g.rejected("smf", 0, nil)
}

func TestReloadedHalfCloseTimeoutAppliesToNewConnections(t *testing.T) {
	g := newPathRig(t, nil)
	if g.h.relayerFor(0) != g.h.relayer || g.h.relayerFor(halfClose) != g.h.relayer {
		t.Fatal("without a changed half_close_timeout the handler's relayer must be used")
	}
	// The reload: a shorter half_close_timeout (design 7 step 3).
	const short = 7 * time.Second
	set := g.cfg.settings
	set.Limits.HalfCloseTimeout = short
	g.store.Swap(g.store.Load().WithSettings(set))
	for i := 0; i < 2; i++ {
		client, up := g.established()
		closeWrite(t, client)
		g.finClosed(up)
		// The upstream does not close: the half-close timer ends the
		// connection after the new timeout, with a reset.
		g.awaitTimers(1)
		g.clock.Advance(short)
		g.reset(client)
		g.wait()
	}
	if r := g.h.reloaded.Load(); r == nil || r.halfClose != short || g.h.relayerFor(short) != r {
		t.Fatalf("the relayer of the reloaded timeout = %+v, want one with %v, built once", r, short)
	}
}
