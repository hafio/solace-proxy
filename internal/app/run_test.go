package app

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync/atomic"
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

// spyClock counts the readings of a real clock.
type spyClock struct {
	model.Clock
	calls atomic.Int64
}

func (s *spyClock) Now() time.Time {
	s.calls.Add(1)
	return s.Clock.Now()
}

func TestDataPlaneRunsOnTheWallClockAndCarriesItsSettings(t *testing.T) {
	r := newRig(t, baseConfig)
	// The control clock starts at the wall time: the round published at start
	// carries a valid_until of publish time + 12 s (design 4.9, R28), which the
	// data plane judges on the wall clock. A control clock set years back
	// would publish an expired round and every route would give signal-lost.
	r.clock = &notifyClock{FakeClock: testkit.NewFakeClock(time.Now()), timers: make(chan time.Duration, 256)}
	r.proc.Clock = r.clock
	spy := &spyClock{Clock: model.NewSystemClock()}
	r.proc.WallClock = spy
	a := r.up()
	before := spy.calls.Load()
	// Every route refuses with starting while the group warms up (design 4.9,
	// R26), so the client is reset.
	expectReset(t, testkit.Addr(r.sock("127.0.0.1:55555")))
	if spy.calls.Load() <= before {
		t.Errorf("the connection path did not read the wall clock")
	}
	// The reason is the route's, not "cap-global": the route tables carry the
	// settings of the config (a table without them admits nothing).
	_, metrics := get(t, a, "/metrics")
	if !strings.Contains(metrics, `solace_proxy_connection_rejects_total{listener="smf",reason="starting"} 1`) {
		t.Errorf("/metrics lacks the reject with reason starting:\n%s", grep(metrics, "connection_rejects"))
	}
	if got := a.tableStore.Load().Settings().Limits.MaxConnections; got != a.cfg.Limits.MaxConnections || got == 0 {
		t.Errorf("route tables carry max_connections %d, want %d", got, a.cfg.Limits.MaxConnections)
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
