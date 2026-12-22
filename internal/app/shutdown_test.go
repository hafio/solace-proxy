package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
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
	// Listeners closed: the OS refuses. That step 3 waits for the accept loops
	// is pinned by TestShutdownWaitsForTheAcceptLoopsToEnd.
	addr := testkit.Addr(l.r.sock("127.0.0.1:55555"))
	if c, err := net.DialTimeout("tcp", addr, testkit.Wait); err == nil {
		_ = c.Close()
		t.Fatalf("a connect after step 3 succeeded")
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
	// Over the socket, not the handler: the endpoint is served in the drain.
	hc := &http.Client{Timeout: testkit.Wait}
	resp, err := hc.Get("http://" + testkit.Addr(l.r.sock(adminBind)) + "/readyz")
	if err != nil {
		t.Fatalf("GET /readyz during the drain: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("/readyz during the drain = %d, want 503", resp.StatusCode)
	}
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
	// awaitTimer tells timers apart by their duration only, and a request that
	// starts at the tick after the drain gets one of finalBound too (its limit
	// is 2 s away). With the prober closed the only timers are the stop's.
	a.prober.Close()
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
	// Only the lines of the shutdown: another component has its own ERROR
	// lines.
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

// heldSocket is a listening socket whose Accept and SetDeadline do not report
// the close until the test releases them, so the accept loop does not end.
type heldSocket struct {
	*net.TCPListener
	entered chan struct{}
	once    *sync.Once
	release chan struct{}
}

func (h heldSocket) Accept() (net.Conn, error) {
	h.once.Do(func() { close(h.entered) })
	c, err := h.TCPListener.Accept()
	if errors.Is(err, net.ErrClosed) {
		<-h.release
	}
	return c, err
}

func (h heldSocket) SetDeadline(d time.Time) error {
	err := h.TCPListener.SetDeadline(d)
	if errors.Is(err, net.ErrClosed) {
		<-h.release
	}
	return err
}

// startHeld is an instance whose smf listener has a heldSocket, with the accept
// loop inside Accept, and the function that releases it.
func startHeld(t *testing.T) (*rig, *instance, func()) {
	t.Helper()
	r := newRig(t, defaultShutdown)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	free := func() { once.Do(func() { close(release) }) }
	r.listen = func(bind string) (proxy.Socket, error) {
		s := testkit.Listen(t)
		r.socks[bind] = s
		if bind == "127.0.0.1:55555" {
			return heldSocket{TCPListener: s, entered: entered, once: new(sync.Once), release: release}, nil
		}
		return s, nil
	}
	a := r.up()
	t.Cleanup(free) // before the stop of the rig, which joins the loop
	select {
	case <-entered:
	case <-time.After(testkit.Wait):
		t.Fatal("the accept loop did not start")
	}
	return r, a, free
}

// Step 3 returns when the accept loops have ended, not when the sockets are
// closed.
func TestShutdownWaitsForTheAcceptLoopsToEnd(t *testing.T) {
	r, a, free := startHeld(t)
	done := stopAsync(a)
	r.clock.awaitTimer(t, testPreStop)
	r.clock.Advance(testPreStop)
	r.clock.awaitTimer(t, stopBound) // step 3 waits, bounded
	if got := r.log.lines(`msg="shutdown: listening sockets closed"`); len(got) != 0 {
		t.Fatal("step 3 went on while an accept loop was running")
	}
	notDone(t, done, "an accept loop had not ended")
	free()
	r.clock.awaitTimer(t, testDrain)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
}

// An accept loop that does not end is an ERROR and exit code 1.
func TestShutdownAStuckAcceptLoopIsAnError(t *testing.T) {
	r, a, _ := startHeld(t)
	r.stopFails = true
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := runWait(a, ctx, nil)
	r.clock.awaitTimer(t, testPreStop)
	r.clock.Advance(testPreStop)
	r.clock.awaitTimer(t, stopBound) // step 3
	r.clock.Advance(stopBound)
	r.clock.awaitTimer(t, stopBound) // the reload triggers, which end
	r.clock.awaitTimer(t, stopBound) // the teardown of the accept loops
	r.clock.Advance(stopBound)
	err := await(t, done)
	if err == nil || !strings.Contains(err.Error(), "the end of the accept loops did not end within 10s") {
		t.Fatalf("wait = %v, want the error that names the accept loops", err)
	}
	if got := r.log.lines("level=ERROR", "component=app", `msg="stop did not complete"`); len(got) != 1 {
		t.Errorf("ERROR line:\n%s", r.log.String())
	}
}

// A connection that is admitted after the first count of the drain (accepted
// just before step 3) must not make the figure negative.
func TestShutdownDrainLineNeverCountsBelowZeroEnded(t *testing.T) {
	l := startLive(t, shutdownConfig("0s", "40s", "0s"))
	l.open()
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, testDrain)
	for _, client := range []string{"192.0.2.1:4000", "192.0.2.2:4000"} {
		var entry *proxy.Entry
		entry, reason := l.a.registry.Admit(proxy.Admission{
			Listener: "smf", Client: netip.MustParseAddrPort(client),
			Close: func() { entry.Release() }, MaxConnections: 10,
		})
		if entry == nil {
			t.Fatalf("Admit refused: %v", reason)
		}
	}
	l.r.clock.Advance(testDrain)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
	if got := l.r.log.lines(`msg="shutdown: drain over"`, "open_at_start=1", "ended=0", "open_at_end=3"); len(got) != 1 {
		t.Errorf("drain line:\n%s", l.r.log.String())
	}
}

// gatedSocket is an admin socket whose Accept fails when the test says so.
type gatedSocket struct {
	fail   chan error
	closed chan struct{}
	once   *sync.Once
}

func (g gatedSocket) Accept() (net.Conn, error) {
	select {
	case err := <-g.fail:
		return nil, err
	case <-g.closed:
		return nil, net.ErrClosed
	}
}
func (g gatedSocket) SetDeadline(time.Time) error { return nil }
func (g gatedSocket) Close() error {
	g.once.Do(func() { close(g.closed) })
	return nil
}
func (g gatedSocket) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9900} }

// An admin endpoint that fails while the shutdown runs is logged when it
// happens and makes the run fail.
func TestAdminEndpointFailureDuringTheShutdownIsLoggedAndReturned(t *testing.T) {
	r := newRig(t, defaultShutdown)
	admin := gatedSocket{fail: make(chan error, 1), closed: make(chan struct{}), once: new(sync.Once)}
	r.listen = func(bind string) (proxy.Socket, error) {
		if bind == adminBind {
			return admin, nil
		}
		s := testkit.Listen(t)
		r.socks[bind] = s
		return s, nil
	}
	a := r.up()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := runWait(a, ctx, nil)
	r.clock.awaitTimer(t, testPreStop)
	admin.fail <- errors.New("accept broke")
	eventually(t, "the ERROR line", func() bool {
		return len(r.log.lines("level=ERROR", "the admin endpoint failed", "accept broke")) == 1
	})
	r.clock.Advance(testPreStop)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "accept broke") {
		t.Fatalf("wait = %v, want the admin endpoint's error", err)
	}
}

// The step of an ignored signal names a step also before the sequence has
// stored its first one, and says teardown while the pieces come down.
func TestIgnoredSignalNamesAStepAtBothEnds(t *testing.T) {
	r := newRig(t, defaultShutdown)
	a := r.up()
	hold, inTeardown := make(chan struct{}), make(chan struct{})
	a.onStop(func() error {
		close(inTeardown)
		<-hold
		return nil
	})
	sig := make(chan os.Signal, 4)
	sig <- syscall.SIGTERM
	sig <- syscall.SIGTERM // read while the stop begins
	done := runWait(a, context.Background(), sig)
	eventually(t, "the second signal's line", func() bool {
		return len(r.log.lines("the signal is ignored")) == 1
	})
	r.clock.awaitTimer(t, testPreStop)
	r.clock.Advance(testPreStop)
	select {
	case <-inTeardown:
	case <-time.After(testkit.Wait):
		t.Fatal("the teardown did not start")
	}
	sig <- syscall.SIGINT
	eventually(t, "the line during the teardown", func() bool {
		return len(r.log.lines("the signal is ignored", "signal=interrupt", "step=teardown")) == 1
	})
	close(hold)
	if err := await(t, done); err != nil {
		t.Fatalf("wait = %v", err)
	}
	if got := r.log.lines("the signal is ignored", "<nil>"); len(got) != 0 {
		t.Errorf("a line without a step: %v", got)
	}
}
