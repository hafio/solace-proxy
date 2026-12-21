package app

import (
	"context"
	"io"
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

// The shutdown settings of the tests; each is distinct, so awaitTimer can tell
// the waits apart from each other and from the prober's timers.
const (
	testPreStop = 7 * time.Second
	testDrain   = 40 * time.Second
	testSpread  = 6 * time.Second
)

// shutdownConfig is baseConfig with the three shutdown settings.
func shutdownConfig(pre, drain, spread string) string {
	return withConfig("", "", "shutdown:\n  pre_stop_delay: "+pre+"\n  drain_timeout: "+drain+"\n  close_spread: "+spread+"\n")
}

var defaultShutdown = shutdownConfig("7s", "40s", "6s")

// redirectDial dials one fixed local address whatever the proxy asked for.
type redirectDial struct{ addr string }

func (d redirectDial) DialContext(ctx context.Context, _ model.DialSpec) (net.Conn, error) {
	var nd net.Dialer
	return nd.DialContext(ctx, "tcp", d.addr)
}

// live is an instance whose routes dial a local upstream listener, so that a
// client connection is relayed.
type live struct {
	t  *testing.T
	r  *rig
	a  *instance
	up *net.TCPListener
}

func startLive(t *testing.T, cfg string) *live {
	t.Helper()
	r := newRig(t, cfg)
	up := testkit.Listen(t)
	r.proc.Dialer = redirectDial{addr: testkit.Addr(up)}
	a := r.up()
	round(a, 1, "A", "N")
	round(a, 2, "A", "N")
	return &live{t: t, r: r, a: a, up: up}
}

// open connects a client to the smf listener and returns both ends of the
// relayed connection, after a byte has gone each way.
func (l *live) open() (client, upstream net.Conn) {
	l.t.Helper()
	client = testkit.Dial(l.t, testkit.Addr(l.r.sock("127.0.0.1:55555")), testkit.Wait)
	upstream = testkit.Accept(l.t, l.up, testkit.Wait)
	relays(l.t, client, upstream)
	return client, upstream
}

// relays checks that a byte goes both ways between the two ends.
func relays(t *testing.T, client, upstream net.Conn) {
	t.Helper()
	if _, err := client.Write([]byte("c")); err != nil {
		t.Fatalf("client write: %v", err)
	}
	if got := testkit.ReadFull(t, upstream, 1, testkit.Wait); string(got) != "c" {
		t.Fatalf("upstream read %q", got)
	}
	if _, err := upstream.Write([]byte("u")); err != nil {
		t.Fatalf("upstream write: %v", err)
	}
	if got := testkit.ReadFull(t, client, 1, testkit.Wait); string(got) != "u" {
		t.Fatalf("client read %q", got)
	}
}

// expectFIN checks that the proxy ended the connection with a FIN, not a reset.
func expectFIN(t *testing.T, c net.Conn) {
	t.Helper()
	if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
		t.Fatalf("the peer saw %v, want a FIN (io.EOF)", err)
	}
}

// stopAsync runs a.stop on a goroutine.
func stopAsync(a *instance) <-chan error {
	done := make(chan error, 1)
	go func() { done <- a.stop() }()
	return done
}

func notDone(t *testing.T, done <-chan error, what string) {
	t.Helper()
	select {
	case err := <-done:
		t.Fatalf("the stop ended (%v) while %s", err, what)
	default:
	}
}

func TestShutdownReportsNotReadyBeforeAnyWait(t *testing.T) {
	l := startLive(t, defaultShutdown)
	if code, body := get(t, l.a, "/readyz"); code != 200 {
		t.Fatalf("before the stop: %d %s, want 200", code, body)
	}
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testPreStop) // inside step 2: nothing has been waited out
	if code, body := get(t, l.a, "/readyz"); code != 503 || !strings.Contains(body, "draining") {
		t.Fatalf("during pre_stop_delay: %d %s, want 503 draining", code, body)
	}
	if got := l.r.log.lines("msg=\"shutdown: not ready\"", "step=not-ready", "pre_stop_delay=7s", "drain_timeout=40s", "close_spread=6s"); len(got) != 1 {
		t.Errorf("not-ready line:\n%s", l.r.log.String())
	}
	l.r.clock.Advance(testPreStop)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	// No connection: every figure is 0 and the steps ran in order.
	for _, want := range [][]string{
		{"msg=\"shutdown: waited while still accepting\"", "step=pre-stop-delay", "pre_stop_delay=7s"},
		{"msg=\"shutdown: listening sockets closed\"", "step=close-listeners", "listeners=2"},
		{"msg=\"shutdown: drain over\"", "step=drain", "open_at_start=0", "ended=0", "open_at_end=0"},
		{"msg=\"shutdown: the rest closed\"", "step=close-rest", "close_spread=6s", "closed=0", "open_at_end=0"},
	} {
		if got := l.r.log.lines(want...); len(got) != 1 {
			t.Errorf("want one line with %v in\n%s", want, l.r.log.String())
		}
	}
}

func TestShutdownStillAcceptsDuringPreStopDelayAndClosesListenersAfterIt(t *testing.T) {
	l := startLive(t, defaultShutdown)
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testPreStop)
	// A client that connects inside the window is served as usual.
	client, upstream := l.open()
	notDone(t, done, "the delay had not passed")
	l.r.clock.Advance(testPreStop)
	l.r.clock.awaitTimer(t, testDrain) // step 3 is over: the drain waits
	// Listeners closed: the OS refuses, and the accept loops have ended.
	addr := testkit.Addr(l.r.sock("127.0.0.1:55555"))
	if c, err := net.DialTimeout("tcp", addr, testkit.Wait); err == nil {
		_ = c.Close()
		t.Fatalf("a connect after step 3 succeeded")
	}
	ended := make(chan struct{})
	go func() {
		for _, lp := range l.a.loops {
			_ = lp.Close()
		}
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(testkit.Wait):
		t.Fatalf("an accept loop has not ended")
	}
	// The open connection keeps relaying through the drain.
	relays(t, client, upstream)
	_ = client.Close()
	_ = upstream.Close()
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
}

func TestShutdownDrainEndsAtOnceWhenTheLastConnectionEnds(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "40s", "6s"))
	client, upstream := l.open()
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testDrain)
	relays(t, client, upstream)
	_ = client.Close()
	_ = upstream.Close()
	// No advance of the clock: the end of the connection is what goes on.
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	if got := l.r.log.lines("msg=\"shutdown: drain over\"", "open_at_start=1", "ended=1", "open_at_end=0"); len(got) != 1 {
		t.Errorf("drain line:\n%s", l.r.log.String())
	}
}

func TestShutdownDrainEndsExactlyAtDrainTimeout(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "40s", "6s"))
	client, upstream := l.open()
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testDrain)
	l.r.clock.Advance(testDrain - time.Second)
	notDone(t, done, "the drain had a second to run")
	relays(t, client, upstream)
	l.r.clock.Advance(time.Second)
	expectFIN(t, client)
	expectFIN(t, upstream)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	for _, want := range [][]string{
		{"msg=\"shutdown: drain over\"", "drain_timeout=40s", "open_at_start=1", "ended=0", "open_at_end=1"},
		{"msg=\"shutdown: the rest closed\"", "closed=1", "open_at_end=0"},
	} {
		if got := l.r.log.lines(want...); len(got) != 1 {
			t.Errorf("want one line with %v in\n%s", want, l.r.log.String())
		}
	}
}

func TestShutdownClosesTheRestGracefullyAndSpreadOverCloseSpread(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "40s", "6s"))
	var clients, upstreams [3]net.Conn
	for i := range clients {
		clients[i], upstreams[i] = l.open()
	}
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testDrain)
	l.r.clock.Advance(testDrain)
	// Three connections over 6 s: the first at once, then at 2 s and 4 s.
	expectFIN(t, clients[0])
	expectFIN(t, upstreams[0])
	eventually(t, "the first close", func() bool { return l.a.registry.OpenTotal() == 2 })
	relays(t, clients[1], upstreams[1])
	relays(t, clients[2], upstreams[2])
	l.r.clock.Advance(2 * time.Second)
	expectFIN(t, clients[1])
	eventually(t, "the second close", func() bool { return l.a.registry.OpenTotal() == 1 })
	relays(t, clients[2], upstreams[2])
	l.r.clock.Advance(2 * time.Second)
	expectFIN(t, clients[2])
	expectFIN(t, upstreams[1])
	expectFIN(t, upstreams[2])
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	for _, want := range [][]string{
		{"msg=\"shutdown: drain over\"", "open_at_start=3", "ended=0", "open_at_end=3"},
		{"msg=\"shutdown: the rest closed\"", "close_spread=6s", "closed=3", "open_at_end=0"},
	} {
		if got := l.r.log.lines(want...); len(got) != 1 {
			t.Errorf("want one line with %v in\n%s", want, l.r.log.String())
		}
	}
}

func TestShutdownRemainderIsAWarningAndExitCodeZero(t *testing.T) {
	r := newRig(t, shutdownConfig("0s", "40s", "6s"))
	a := r.up()
	// A connection whose close function does nothing never leaves the
	// registry, as one blocked on a peer that does not read would not.
	entry, reason := a.registry.Admit(proxy.Admission{
		Listener: "smf", Client: netip.MustParseAddrPort("192.0.2.1:4000"),
		Close: func() {}, MaxConnections: 10,
	})
	if entry == nil {
		t.Fatalf("Admit refused: %v", reason)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := runWait(a, ctx, nil)
	r.clock.awaitTimer(t, testDrain)
	r.clock.Advance(testDrain)
	r.clock.awaitTimer(t, finalBound)
	r.clock.Advance(finalBound)
	if err := await(t, done); err != nil {
		t.Fatalf("wait = %v, want nil: the remainder alone is not a failure", err)
	}
	if got := r.log.lines("level=WARN", "connections are still open after the close", "open=1"); len(got) != 1 {
		t.Errorf("remainder warning:\n%s", r.log.String())
	}
	if got := r.log.lines("msg=\"shutdown: the rest closed\"", "closed=1", "open_at_end=1"); len(got) != 1 {
		t.Errorf("rest line:\n%s", r.log.String())
	}
	// Only the lines of the shutdown: the prober, on a clock that moved 42 s,
	// has its own ERROR (its resolver never answers in the rig).
	if got := r.log.lines("level=ERROR", "component=app"); len(got) != 0 {
		t.Errorf("an ERROR line for the remainder: %v", got)
	}
	if got := r.log.lines("msg=stopped"); len(got) != 1 {
		t.Errorf("stopped line:\n%s", r.log.String())
	}
}

func TestAFurtherSignalDuringTheShutdownIsALoggedNoOp(t *testing.T) {
	r := newRig(t, defaultShutdown)
	a := r.up()
	sig := make(chan os.Signal, 2)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := runWait(a, ctx, sig)
	r.clock.awaitTimer(t, testPreStop)
	sig <- syscall.SIGTERM
	eventually(t, "the log line for the further signal", func() bool {
		return len(r.log.lines("shutdown is running; the signal is ignored", "step=pre-stop-delay")) == 1
	})
	notDone(t, done, "a further signal had arrived")
	r.clock.Advance(testPreStop)
	if err := await(t, done); err != nil {
		t.Fatalf("wait = %v", err)
	}
}

func TestShutdownWithEverySettingAtZeroSkipsTheWaits(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "0s", "0s"))
	client, upstream := l.open()
	done := stopAsync(l.a)
	// The clock never moves: no wait of a setting is armed.
	expectFIN(t, client)
	expectFIN(t, upstream)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	if got := l.r.log.lines("msg=\"shutdown: drain over\"", "drain_timeout=0s", "open_at_start=1", "ended=0", "open_at_end=1"); len(got) != 1 {
		t.Errorf("drain line:\n%s", l.r.log.String())
	}
}

func TestStopDuringWarmUpRunsTheSameSequence(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up() // no round yet: warming up
	if !a.ready.Readiness().WarmingUp {
		t.Fatalf("the instance is not warming up")
	}
	if err := a.stop(); err != nil {
		t.Fatalf("stop = %v", err)
	}
	if got := a.ready.Readiness(); !got.Draining || got.Ready() {
		t.Errorf("after the stop: %+v, want draining", got)
	}
	if got := r.log.lines("msg=\"shutdown: drain over\"", "open_at_start=0"); len(got) != 1 {
		t.Errorf("drain line:\n%s", r.log.String())
	}
}

func TestHealthzStaysOKThroughADrainLongerThanTheStalenessLimit(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "100s", "6s"))
	client, upstream := l.open()
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, 100*time.Second)
	// Twenty intervals pass, twice the limit of /healthz (10 * interval).
	l.r.clock.Advance(20 * l.a.probeInterval())
	eventually(t, "/healthz to read the beats of the round runner and the watchdog", func() bool {
		code, _ := get(t, l.a, "/healthz")
		return code == 200
	})
	var names []string
	for _, h := range l.a.beats.Heartbeats() {
		names = append(names, h.Name())
	}
	if strings.Join(names, ",") != "rounds,watchdog" {
		t.Errorf("heartbeats watched during the drain = %v, want the runner and the watchdog only (the loops ended on purpose)", names)
	}
	relays(t, client, upstream)
	_ = client.Close()
	_ = upstream.Close()
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
}
