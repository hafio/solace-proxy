package app

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// runResult runs Run on a goroutine and returns the channel of its result.
func runResult(ctx context.Context, p Process) <-chan error {
	done := make(chan error, 1)
	go func() { done <- Run(ctx, p) }()
	return done
}

func await(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(testkit.Wait):
		t.Fatalf("Run did not return within %v", testkit.Wait)
		return nil
	}
}

func TestRunStopsOnASignalAndClosesEverything(t *testing.T) {
	r := newRig(t, baseConfig)
	sig := make(chan os.Signal, 1)
	r.proc.Signals = sig
	done := runResult(context.Background(), r.proc)
	sig <- syscall.SIGTERM
	if err := await(t, done); err != nil {
		t.Fatalf("Run = %v, want nil after a clean stop\nlog:\n%s", err, r.log.String())
	}
	if got := r.log.lines("component=app", "msg=stopping", "cause=\"signal terminated\""); len(got) != 1 {
		t.Errorf("stopping line:\n%s", r.log.String())
	}
	if got := r.log.lines("component=app", "msg=stopped"); len(got) != 1 {
		t.Errorf("stopped line:\n%s", r.log.String())
	}
	for _, bind := range []string{adminBind, "127.0.0.1:55555", "127.0.0.1:55556"} {
		socketClosed(t, r.sock(bind))
	}
}

func TestRunStopsWhenTheContextIsCancelled(t *testing.T) {
	r := newRig(t, baseConfig)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := await(t, runResult(ctx, r.proc)); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	if got := r.log.lines("msg=stopping", "cause=\"context cancelled\""); len(got) != 1 {
		t.Errorf("stopping line:\n%s", r.log.String())
	}
	socketClosed(t, r.sock("127.0.0.1:55555"))
}

func TestRunReturnsTheStartError(t *testing.T) {
	r := newRig(t, baseConfig)
	r.proc.ReadFile = func(string) ([]byte, error) { return nil, errors.New("no such file") }
	if err := await(t, runResult(context.Background(), r.proc)); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("Run = %v, want the start error", err)
	}
}

// brokenSocket is a socket whose Accept fails for good, as a listener whose
// descriptor went bad does.
type brokenSocket struct{}

func (brokenSocket) Accept() (net.Conn, error)   { return nil, errors.New("accept broke") }
func (brokenSocket) SetDeadline(time.Time) error { return nil }
func (brokenSocket) Close() error                { return nil }
func (brokenSocket) Addr() net.Addr              { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9900} }

func TestRunStopsAndFailsWhenTheAdminEndpointFails(t *testing.T) {
	r := newRig(t, baseConfig)
	r.listen = func(bind string) (proxy.Socket, error) {
		if bind == adminBind {
			return brokenSocket{}, nil
		}
		l := testkit.Listen(t)
		r.socks[bind] = l
		return l, nil
	}
	err := await(t, runResult(context.Background(), r.proc))
	if err == nil || !strings.Contains(err.Error(), "accept broke") {
		t.Fatalf("Run = %v, want the admin endpoint's error", err)
	}
	if got := r.log.lines("msg=stopping", "cause=\"admin endpoint failed\""); len(got) != 1 {
		t.Errorf("stopping line:\n%s", r.log.String())
	}
	socketClosed(t, r.sock("127.0.0.1:55555"))
}

func TestStopIsBoundedWhenAConnectionNeverEnds(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	// An admitted connection whose close function does nothing never leaves
	// the registry, as a connection stuck in a write would not.
	entry, reason := a.registry.Admit(proxy.Admission{
		Listener: "smf", Client: netip.MustParseAddrPort("192.0.2.1:4000"),
		Close: func() {}, MaxConnections: 10,
	})
	if entry == nil {
		t.Fatalf("Admit refused: %v", reason)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- a.stop() }()
	r.clock.awaitTimer(t, stopBound)
	r.clock.Advance(stopBound)
	select {
	case err := <-stopped:
		if err == nil || !strings.Contains(err.Error(), "the wait for open connections did not end within 10s") {
			t.Fatalf("stop = %v, want the bounded wait's error", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatalf("stop did not return after its bound passed")
	}
	if !a.ready.Readiness().Draining {
		t.Errorf("a stop did not report draining")
	}
	socketClosed(t, r.sock("127.0.0.1:55555"))
}

func TestWaitReportsAStopThatDidNotComplete(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	if entry, reason := a.registry.Admit(proxy.Admission{
		Listener: "smf", Client: netip.MustParseAddrPort("192.0.2.1:4000"),
		Close: func() {}, MaxConnections: 10,
	}); entry == nil {
		t.Fatalf("Admit refused: %v", reason)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() { done <- a.wait(ctx, nil) }()
	r.clock.awaitTimer(t, stopBound)
	r.clock.Advance(stopBound)
	err := await(t, done)
	if err == nil || !strings.Contains(err.Error(), "did not end within 10s") {
		t.Fatalf("wait = %v, want the stop's error", err)
	}
	if got := r.log.lines("level=ERROR", "stop did not complete"); len(got) != 1 {
		t.Errorf("error line:\n%s", r.log.String())
	}
	if got := r.log.lines("msg=stopped"); len(got) != 0 {
		t.Errorf("a stop that did not complete logged stopped")
	}
}

func TestStopTwiceDoesNothingTheSecondTime(t *testing.T) {
	a := newRig(t, baseConfig).up()
	if err := a.stop(); err != nil {
		t.Fatalf("first stop: %v", err)
	}
	if err := a.stop(); err != nil {
		t.Fatalf("second stop: %v", err)
	}
	if len(a.teardown) != 0 {
		t.Errorf("%d teardowns left", len(a.teardown))
	}
}

// drSNIConfig is a dr config with one sni listener, for the tests that need a
// connection to wait in the peek.
const drSNIConfig = `version: 1
mode: dr
group: test-group
sites:
  - name: site-a
    nodes:
      - { name: a1, host: a1.example.test }
      - { name: a2, host: a2.example.test }
  - name: site-b
    nodes:
      - { name: b1, host: b1.example.test }
      - { name: b2, host: b2.example.test }
probes:
  semp:
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
vpns:
  - name: orders
listeners:
  - name: tls
    bind: "127.0.0.1:55557"
    protocol: tcps
    backend_port: 55443
    sni:
      routes:
        - { host: orders.example.test, vpn: orders }
admin:
  bind: "127.0.0.1:9900"
`

// eventually polls cond until it holds or testkit.Wait passes.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not happen within %v", what, testkit.Wait)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestSocketDeadlinesRunOnTheWallClockAndRoutesCarryTheSettings pins the data
// plane's clock: the control clock of the rig stands at 2026-01-01, so a peek
// deadline taken from it would lie in the past and the connection would end
// with peek-timeout. A client that sends its ClientHello after a pause gets the
// route's reason, starting, because the handler's socket deadlines come from
// the wall clock (design 8).
func TestSocketDeadlinesRunOnTheWallClockAndRoutesCarryTheSettings(t *testing.T) {
	r := newRig(t, drSNIConfig)
	a := r.up()
	c, err := net.DialTimeout("tcp", testkit.Addr(r.sock("127.0.0.1:55557")), testkit.Wait)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	time.Sleep(150 * time.Millisecond)
	// A ClientHello is all the test sends; the proxy resets the connection, so
	// the handshake fails.
	hello := tls.Client(c, &tls.Config{ServerName: "orders.example.test", MinVersion: tls.VersionTLS12, InsecureSkipVerify: true}) // #nosec G402
	_ = hello.Handshake()
	rejects := func() string {
		_, m := get(t, a, "/metrics")
		return grep(m, "connection_rejects")
	}
	eventually(t, "the reject", func() bool { return strings.Contains(rejects(), `reason="starting"`) })
	if got := rejects(); !strings.Contains(got, `solace_proxy_connection_rejects_total{listener="tls",reason="starting"} 1`) || strings.Contains(got, "peek-timeout") {
		t.Errorf("rejects:\n%s\nwant one reject with reason starting and no peek-timeout", got)
	}
	// The reason is the route's, not "cap-global": the route tables carry the
	// settings of the config (a table without them admits nothing).
	if got := a.tableStore.Load().Settings().Limits.MaxConnections; got != a.cfg.Limits.MaxConnections || got == 0 {
		t.Errorf("route tables carry max_connections %d, want %d", got, a.cfg.Limits.MaxConnections)
	}
}

// TestConnectionsAreDecidedOnTheControlClock pins F3: valid_until and the holds
// are stamped on the control clock, so the connection path judges them on it.
// With the rig's clocks (control 2026-01-01, wall now) a connection after two
// (A, N) rounds must dial a1, and one after the control clock has passed
// valid_until with no further round must be reset with signal-lost.
func TestConnectionsAreDecidedOnTheControlClock(t *testing.T) {
	r := newRig(t, baseConfig)
	dialer := &recDialer{}
	r.proc.Dialer = dialer
	a := r.up()
	round(a, 1, "A", "N")
	round(a, 2, "A", "N")
	expectReset(t, testkit.Addr(r.sock("127.0.0.1:55555"))) // the recorded dial fails, so the client is reset
	got := dialer.dials()
	if len(got) != 1 || got[0].Addr.String() != "192.0.2.1:55555" {
		t.Fatalf("dials after two (A, N) rounds = %+v, want one dial to a1 at 192.0.2.1:55555", got)
	}
	// Past valid_until = publish time + (fall + 2) * interval: no round, no
	// watchdog (the prober is closed, so nothing publishes), only the clock.
	a.prober.Close()
	r.clock.Advance(time.Duration(a.cfg.Probes.Fall+2)*a.cfg.Probes.Interval + time.Second)
	expectReset(t, testkit.Addr(r.sock("127.0.0.1:55555")))
	if n := len(dialer.dials()); n != 1 {
		t.Errorf("%d dials in all, want the one before the expiry only", n)
	}
	_, metrics := get(t, a, "/metrics")
	if !strings.Contains(metrics, `solace_proxy_connection_rejects_total{listener="smf",reason="signal-lost"} 1`) {
		t.Errorf("/metrics lacks the reject with reason signal-lost:\n%s", grep(metrics, "connection_rejects"))
	}
	for _, st := range routeStates(t, a) {
		if st == "dial" {
			t.Errorf("/status still shows a dial past valid_until: %v", routeStates(t, a))
		}
	}
}

// grep returns the lines of text that contain sub.
func grep(text, sub string) string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, sub) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func TestHeartbeatsCoverTheRoundsTheWatchdogAndEveryAcceptLoop(t *testing.T) {
	a := newRig(t, baseConfig).up()
	var names []string
	for _, h := range a.beats.Heartbeats() {
		names = append(names, h.Name())
	}
	want := []string{"rounds", "watchdog", "accept-smf", "accept-smf2"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("heartbeats = %v, want %v", names, want)
	}
	if code, body := get(t, a, "/healthz"); code != 200 {
		t.Errorf("/healthz = %d %s", code, body)
	}
	// Staleness is measured against the interval in force.
	if got := a.probeInterval(); got != 3*time.Second {
		t.Errorf("probeInterval = %v, want 3s", got)
	}
}

// TestEachAcceptLoopBeatsOnItsOwnAccept pins that every accept loop has its own
// heartbeat: the beat of a loop moves when a client connects to that listener
// and to no other.
func TestEachAcceptLoopBeatsOnItsOwnAccept(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	last := func(name string) time.Time {
		for _, h := range a.beats.Heartbeats() {
			if h.Name() == name {
				return h.Last()
			}
		}
		t.Fatalf("no heartbeat named %s", name)
		return time.Time{}
	}
	start := r.clock.Now()
	for i, bind := range []string{"127.0.0.1:55555", "127.0.0.1:55556"} {
		self, other := "accept-smf", "accept-smf2"
		if i == 1 {
			self, other = other, self
		}
		otherBefore := last(other)
		r.clock.Advance(time.Second)
		now := r.clock.Now()
		expectReset(t, testkit.Addr(r.sock(bind)))
		eventually(t, self+" beat", func() bool { return last(self).Equal(now) })
		if got := last(other); !got.Equal(otherBefore) || got.Equal(now) {
			t.Errorf("%s moved to %v when only %s was connected to (it was %v)", other, got, self, otherBefore)
		}
	}
	if !last("accept-smf").After(start) || !last("accept-smf2").After(start) {
		t.Errorf("a loop never beat after the start")
	}
}

// TestEachBindGetsTheClientKeepaliveLeg pins the leg that reaches Listen: the
// client leg, for the admin bind and for every listener (the upstream leg is
// for dials).
func TestEachBindGetsTheClientKeepaliveLeg(t *testing.T) {
	cfg := withConfig("", "", "keepalive:\n  user_timeout: auto\n  client:\n    idle: 21s\n    interval: 7s\n    count: 5\n"+
		"  upstream:\n    idle: 33s\n    interval: 9s\n    count: 4\n")
	r := newRig(t, cfg)
	a := r.up()
	want := model.KeepaliveLeg{Idle: 21 * time.Second, Interval: 7 * time.Second, Count: 5}
	if a.cfg.Keepalive.Client != want || a.cfg.Keepalive.Upstream == want {
		t.Fatalf("the config holds client %+v and upstream %+v, want the distinct client leg %+v", a.cfg.Keepalive.Client, a.cfg.Keepalive.Upstream, want)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, bind := range []string{adminBind, "127.0.0.1:55555", "127.0.0.1:55556"} {
		if got, ok := r.legs[bind]; !ok || got != want {
			t.Errorf("Listen(%s) got the leg %+v (bound: %v), want the client leg %+v", bind, got, ok, want)
		}
	}
}

func TestMetricDropHookLogsOneRateLimitedWarning(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	a.rec.Inc(model.CounterID(9999))
	a.rec.Inc(model.CounterID(9999))
	lines := r.log.lines("level=WARN", "a metric call was dropped")
	if len(lines) != 1 {
		t.Fatalf("%d drop warnings, want 1 (the second is inside the window):\n%s", len(lines), r.log.String())
	}
	r.clock.Advance(time.Minute)
	a.rec.Inc(model.CounterID(9999))
	if got := r.log.lines("a metric call was dropped"); len(got) != 2 {
		t.Fatalf("%d drop warnings after the window, want 2", len(got))
	}
}

// expectReset dials addr and expects the proxy to end the connection (accept,
// then reset). On loopback the reset can reach the client before its dial
// has returned, so it counts at the dial as well as at the first read.
func expectReset(t *testing.T, addr string) {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, testkit.Wait)
	if err != nil {
		if proxy.IsReset(err) {
			return
		}
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer func() { _ = c.Close() }()
	if err := testkit.ExpectClosed(t, c, testkit.Wait); err == nil {
		t.Fatalf("the client was not closed")
	}
}
