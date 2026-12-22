package proxy

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// acceptResult is one scripted return of fakeSocket.Accept.
type acceptResult struct {
	conn net.Conn
	err  error
}

// fakeSocket is a listening socket whose Accept returns what the test
// scripts and then blocks until Close.
type fakeSocket struct {
	results chan acceptResult
	closed  chan struct{}
	once    sync.Once
	// deadlineErr is what SetDeadline returns.
	deadlineErr error
	// onDeadline, when set, runs in SetDeadline: the point between the loop's
	// read of its interval and the next step.
	onDeadline func(time.Time)
	// closeErr makes Close fail and leave the socket open: Accept then
	// returns one listener deadline.
	closeErr error
}

func newFakeSocket() *fakeSocket {
	return &fakeSocket{results: make(chan acceptResult, 16), closed: make(chan struct{})}
}

func (f *fakeSocket) Accept() (net.Conn, error) {
	select {
	case r := <-f.results:
		return r.conn, r.err
	case <-f.closed:
		return nil, net.ErrClosed
	}
}

func (f *fakeSocket) SetDeadline(t time.Time) error {
	if f.onDeadline != nil {
		f.onDeadline(t)
	}
	return f.deadlineErr
}

func (f *fakeSocket) Close() error {
	if f.closeErr != nil {
		f.results <- acceptResult{err: os.ErrDeadlineExceeded}
		return f.closeErr
	}
	f.once.Do(func() { close(f.closed) })
	return nil
}

func (f *fakeSocket) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1} }

// fail scripts one accept error, wrapped the way package net reports it.
func (f *fakeSocket) fail(errno syscall.Errno) {
	f.results <- acceptResult{err: &net.OpError{Op: "accept", Net: "tcp", Err: os.NewSyscallError("accept4", errno)}}
}

// beatSignal is a heartbeat that reports every beat on a channel.
type beatSignal struct {
	beats chan struct{}
}

func newBeatSignal() *beatSignal { return &beatSignal{beats: make(chan struct{}, 1024)} }

func (b *beatSignal) Name() string { return "accept" }

func (b *beatSignal) Beat() {
	select {
	case b.beats <- struct{}{}:
	default:
	}
}

func (b *beatSignal) Last() time.Time { return time.Time{} }

// served collects the connections an accept loop hands to its handler.
type served struct {
	conns chan *net.TCPConn
	binds chan string
}

func newServed() *served {
	return &served{conns: make(chan *net.TCPConn, 16), binds: make(chan string, 16)}
}

func (s *served) handle(c *net.TCPConn, bind string) {
	s.conns <- c
	s.binds <- bind
}

func (s *served) next(t *testing.T) *net.TCPConn {
	t.Helper()
	select {
	case c := <-s.conns:
		t.Cleanup(func() { _ = c.Close() })
		return c
	case <-time.After(testkit.Wait):
		t.Fatalf("no connection reached the handler within %v", testkit.Wait)
		return nil
	}
}

// listenerOptions returns complete options over sock on the fake clock.
func listenerOptions(sock Socket, clock model.Clock, log *slog.Logger, handle func(*net.TCPConn, string)) ListenerOptions {
	return ListenerOptions{
		Socket:    sock,
		Bind:      "127.0.0.1:55555",
		Clock:     clock,
		Logger:    log,
		Limiter:   model.NewLogLimiter(clock, time.Minute),
		Heartbeat: model.NewHeartbeat("accept", clock),
		Interval:  time.Second,
		Handle:    handle,
	}
}

func startTestListener(t *testing.T, o ListenerOptions) *Listener {
	t.Helper()
	l, err := StartListener(o)
	if err != nil {
		t.Fatalf("StartListener: %v", err)
	}
	t.Cleanup(func() {
		_ = l.Close()
		l.Wait()
	})
	return l
}

// closeWithin closes the listener and fails when the accept loop does not
// end.
func closeWithin(t *testing.T, l *Listener) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- l.Close() }()
	select {
	case err := <-done:
		return err
	case <-time.After(testkit.Wait):
		t.Fatalf("the accept loop did not end within %v of Close", testkit.Wait)
		return nil
	}
}

// joinWithin joins the accept loop and the connections of a listener and
// fails when they do not end.
func joinWithin(t *testing.T, l *Listener) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		l.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(testkit.Wait):
		t.Fatalf("the accept loop and its connections did not end within %v", testkit.Wait)
	}
}

// awaitLog waits until the log holds want. The line is written on a
// goroutine of the listener, which gives no other signal, so this polls; it
// never assumes that a wait was long enough.
func awaitLog(t *testing.T, buf *logBuffer, want string) {
	t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for !strings.Contains(buf.String(), want) {
		if time.Now().After(deadline) {
			t.Fatalf("the log does not hold %q after %v: %q", want, testkit.Wait, buf.String())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestNextAcceptBackoff(t *testing.T) {
	want := []time.Duration{5, 10, 20, 40, 80, 160, 320, 640, 1000, 1000}
	var d time.Duration
	for i, w := range want {
		d = nextAcceptBackoff(d)
		if d != w*time.Millisecond {
			t.Fatalf("backoff %d = %v, want %v", i+1, d, w*time.Millisecond)
		}
	}
}

func TestListenerBacksOffOnAcceptErrors(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	log, buf := newTestLog(slog.LevelDebug)
	got := newServed()
	l := startTestListener(t, listenerOptions(sock, clock, log, got.handle))

	// EMFILE, ENOMEM and ENOBUFS do not end the loop: each backs off, from
	// 5 ms doubling (design 6.2, F-G10).
	for i, errno := range []syscall.Errno{syscall.EMFILE, syscall.ENOMEM, syscall.ENOBUFS} {
		sock.fail(errno)
		want := acceptBackoffMin << i
		if d := awaitArmed(t, clock); d != want {
			t.Fatalf("backoff after error %d (%v) = %v, want %v", i+1, errno, d, want)
		}
		clock.Advance(want)
	}

	// An accepted connection resets the backoff.
	_, pc := testkit.Pair(t)
	sock.results <- acceptResult{conn: pc}
	if c := got.next(t); c != pc {
		t.Fatalf("the handler got %v, want the accepted connection", c)
	}
	if bind := <-got.binds; bind != l.Bind() {
		t.Fatalf("the handler got bind %q, want %q", bind, l.Bind())
	}
	sock.fail(syscall.ENFILE)
	if d := awaitArmed(t, clock); d != acceptBackoffMin {
		t.Fatalf("backoff after a success = %v, want %v", d, acceptBackoffMin)
	}
	clock.Advance(acceptBackoffMin)

	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	l.Wait()
	// The line is rate-limited: four errors, one line.
	lines := buf.lines()
	if len(lines) != 1 {
		t.Fatalf("log lines = %q, want one rate-limited line", lines)
	}
	for _, want := range []string{"level=WARN", `msg="accept failed"`, "component=proxy", "bind=127.0.0.1:55555", "backoff=5ms"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("log line %q lacks %q", lines[0], want)
		}
	}
}

func TestListenerCloseEndsABackoffWait(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	log, _ := newTestLog(slog.LevelDebug)
	l := startTestListener(t, listenerOptions(sock, clock, log, newServed().handle))
	sock.fail(syscall.EMFILE)
	awaitArmed(t, clock)
	// The clock does not move: Close itself ends the wait.
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := l.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestListenerDeadlineErrorBacksOff(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	sock.deadlineErr = errors.New("deadline not supported")
	log, buf := newTestLog(slog.LevelDebug)
	l := startTestListener(t, listenerOptions(sock, clock, log, newServed().handle))
	if d := awaitArmed(t, clock); d != acceptBackoffMin {
		t.Fatalf("backoff = %v, want %v", d, acceptBackoffMin)
	}
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := buf.String(); !strings.Contains(got, "set the accept deadline: deadline not supported") {
		t.Fatalf("log %q does not name the failed deadline", got)
	}
}

func TestListenerClosesAConnectionThatIsNotTCP(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	log, buf := newTestLog(slog.LevelDebug)
	got := newServed()
	l := startTestListener(t, listenerOptions(sock, clock, log, got.handle))
	near, far := net.Pipe()
	t.Cleanup(func() { _ = near.Close() })
	// Before the hand-over: a pipe whose far end is closed takes no deadline.
	if err := near.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	sock.results <- acceptResult{conn: far}
	if _, err := near.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("read from the peer of the refused connection: %v, want EOF", err)
	}
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	l.Wait()
	if len(got.conns) != 0 {
		t.Fatal("a connection that is not TCP reached the handler")
	}
	if got := buf.String(); !strings.Contains(got, "level=ERROR") || !strings.Contains(got, "not a TCP connection") {
		t.Fatalf("log %q does not report the connection type", got)
	}
}

func TestListenerCloseReportsASocketThatDoesNotClose(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	sock.closeErr = errors.New("close failed")
	log, _ := newTestLog(slog.LevelDebug)
	l, err := StartListener(listenerOptions(sock, clock, log, newServed().handle))
	if err != nil {
		t.Fatalf("StartListener: %v", err)
	}
	// The loop still ends: it sees the close at its next turn, after the
	// listener deadline.
	err = closeWithin(t, l)
	if err == nil || !errors.Is(err, sock.closeErr) || !strings.Contains(err.Error(), "127.0.0.1:55555") {
		t.Fatalf("Close = %v, want the socket's error with the bind address", err)
	}
	l.Wait()
}

func TestListenerHeartbeatTicksWithoutTraffic(t *testing.T) {
	sock, err := Listen(context.Background(), "127.0.0.1:0", model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	clock := model.NewSystemClock()
	log, buf := newTestLog(slog.LevelDebug)
	hb := newBeatSignal()
	got := newServed()
	o := listenerOptions(sock, clock, log, got.handle)
	o.Heartbeat = hb
	// The listener deadline is a socket deadline, so this test waits in real
	// time: three beats of 10 ms each.
	o.Interval = 10 * time.Millisecond
	l := startTestListener(t, o)
	if l.Heartbeat() != model.Heartbeat(hb) {
		t.Fatal("Heartbeat does not return the heartbeat of the loop")
	}
	for i := 0; i < 3; i++ {
		select {
		case <-hb.beats:
		case <-time.After(testkit.Wait):
			t.Fatalf("beat %d did not come within %v without traffic", i+1, testkit.Wait)
		}
	}
	if len(got.conns) != 0 {
		t.Fatal("a connection reached the handler, the test made none")
	}

	// The loop still accepts after its deadlines.
	c := testkit.Dial(t, l.Addr().String(), testkit.Wait)
	pc := got.next(t)
	if pc.RemoteAddr().String() != c.LocalAddr().String() {
		t.Fatalf("accepted %s, want the dialled connection %s", pc.RemoteAddr(), c.LocalAddr())
	}
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	l.Wait()
	if got := buf.String(); got != "" {
		t.Fatalf("the listener deadline was logged as an error: %q", got)
	}
}

func TestListenReportsABindFailure(t *testing.T) {
	held := testkit.Listen(t)
	_, err := Listen(context.Background(), testkit.Addr(held), model.KeepaliveLeg{Idle: time.Second, Interval: time.Second, Count: 1})
	var op *net.OpError
	if err == nil || !strings.Contains(err.Error(), testkit.Addr(held)) || !errors.As(err, &op) {
		t.Fatalf("Listen on a held port = %v, want an error that names the address and wraps the cause", err)
	}
}

func TestStartListenerRejectsMissingDependencies(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	log, _ := newTestLog(slog.LevelDebug)
	handle := func(*net.TCPConn, string) {}
	for name, change := range map[string]func(*ListenerOptions){
		"socket":    func(o *ListenerOptions) { o.Socket = nil },
		"bind":      func(o *ListenerOptions) { o.Bind = "" },
		"clock":     func(o *ListenerOptions) { o.Clock = nil },
		"logger":    func(o *ListenerOptions) { o.Logger = nil },
		"limiter":   func(o *ListenerOptions) { o.Limiter = nil },
		"heartbeat": func(o *ListenerOptions) { o.Heartbeat = nil },
		"interval":  func(o *ListenerOptions) { o.Interval = 0 },
		"handler":   func(o *ListenerOptions) { o.Handle = nil },
	} {
		o := listenerOptions(newFakeSocket(), clock, log, handle)
		change(&o)
		if l, err := StartListener(o); err == nil || l != nil || !strings.Contains(err.Error(), "proxy: listener:") {
			t.Errorf("StartListener without %s = %v, %v; want an error", name, l, err)
		}
	}
}

func TestListenerLogsASocketClosedOutsideTheProxy(t *testing.T) {
	clock := newNotifyClock()
	sock := newFakeSocket()
	log, buf := newTestLog(slog.LevelDebug)
	l, err := StartListener(listenerOptions(sock, clock, log, newServed().handle))
	if err != nil {
		t.Fatalf("StartListener: %v", err)
	}
	// Not through the listener's Close: the loop meets net.ErrClosed on its
	// own and ends.
	if err := sock.Close(); err != nil {
		t.Fatalf("close the socket: %v", err)
	}
	joinWithin(t, l)
	lines := buf.lines()
	if len(lines) != 1 {
		t.Fatalf("log lines = %q, want the one line of the stopped listener", lines)
	}
	for _, want := range []string{"level=ERROR", "listener stopped: its socket was closed outside the proxy",
		"component=proxy", "bind=127.0.0.1:55555"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("log line %q lacks %q", lines[0], want)
		}
	}
	// A Close after that finds the loop ended and adds no line.
	if err := closeWithin(t, l); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if lines := buf.lines(); len(lines) != 1 {
		t.Fatalf("log lines = %q after Close, want no second line", lines)
	}
}

// startPathListener runs an accept loop on a loopback socket over the
// connection path of the rig: every connection it accepts is handled on the
// rig's plain listener. It returns the listener and its log.
func startPathListener(t *testing.T, g *pathRig) (*Listener, *logBuffer) {
	t.Helper()
	sock, err := Listen(context.Background(), "127.0.0.1:0", g.cfg.settings.Keepalive.Client)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	log, buf := newTestLog(slog.LevelDebug)
	// The listener deadline is a socket deadline, so this clock reads wall
	// time.
	o := listenerOptions(sock, model.NewSystemClock(), log, g.h.Handle)
	o.Bind = bindPlain
	l, err := StartListener(o)
	if err != nil {
		_ = sock.Close()
		t.Fatalf("StartListener: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, buf
}

// panicInTheDial makes the first dial of the rig panic with value: a panic
// before the connection has an upstream leg. The panic waits for gate, so the
// test's connect has returned before the path resets the client: a reset
// that arrives during the connect makes the connect itself fail.
func panicInTheDial(g *pathRig, value string, gate <-chan struct{}) {
	var dials atomic.Int32
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(model.DialSpec) error {
			if dials.Add(1) == 1 {
				<-gate
				panic(value)
			}
			return nil
		}
	})
}

// panicRecorder is a recorder that panics once, when the connection path
// counts a connection as relayed: after the dial and before the relay. The
// panic waits for gate, as in panicInTheDial.
type panicRecorder struct {
	model.Recorder
	armed *atomic.Bool
	value string
	gate  <-chan struct{}
}

func (r panicRecorder) Inc(id model.CounterID, labels ...string) {
	if id == model.CounterConnections && r.armed.CompareAndSwap(true, false) {
		<-r.gate
		panic(r.value)
	}
	r.Recorder.Inc(id, labels...)
}

// panicAfterTheDial makes the path of the first connection that reaches the
// relay panic with value: a panic while the connection has both legs.
func panicAfterTheDial(g *pathRig, value string, gate <-chan struct{}) {
	armed := new(atomic.Bool)
	armed.Store(true)
	g.h.rec = panicRecorder{Recorder: g.rec, armed: armed, value: value, gate: gate}
}

func TestPanicInOneConnectionPathEndsOnlyThatConnection(t *testing.T) {
	// Longer than the cut of the panic value, so its tail must not be logged.
	const tail = "tail-of-the-panic-value"
	value := strings.Repeat("x", model.BrokerTextMax) + tail
	for _, tc := range []struct {
		name    string
		arm     func(g *pathRig, value string, gate <-chan struct{})
		dialled bool
	}{
		{"in the dial", panicInTheDial, false},
		{"after the dial", panicAfterTheDial, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newPathRig(t, nil)
			gate := make(chan struct{})
			release := sync.OnceFunc(func() { close(gate) })
			tc.arm(g, value, gate)
			l, buf := startPathListener(t, g)
			// Registered after the listener's cleanup, so it runs before it:
			// a test that fails early must not leave the path waiting.
			t.Cleanup(release)

			// The panic ends its own connection with a reset, on both legs
			// when the upstream leg exists already. It is let go only when
			// the connect has returned.
			c := tcp(t, testkit.Dial(t, l.Addr().String(), testkit.Wait))
			release()
			if tc.dialled {
				g.reset(g.upstream())
			}
			g.reset(c)
			// The line is written after the deferred steps of the path, so
			// the registry entry and the dial slot are free by then.
			awaitLog(t, buf, "connection path panicked")
			if got := g.reg.OpenTotal(); got != 0 {
				t.Fatalf("%d connections open after the panic, want 0", got)
			}
			if got := g.dialSlots("a"); got != 0 {
				t.Fatalf("%d dial slots taken after the panic, want 0", got)
			}
			line := buf.String()
			for _, want := range []string{"level=ERROR", "component=proxy", "bind=" + bindPlain,
				"panic=" + strings.Repeat("x", model.BrokerTextMax), "stack=", "(*Handler).Handle"} {
				if !strings.Contains(line, want) {
					t.Errorf("log line %q lacks %q", line, want)
				}
			}
			if strings.Contains(line, tail) {
				t.Errorf("the panic value was not cut to %d bytes: %q", model.BrokerTextMax, line)
			}

			// The process goes on: the next connection relays.
			next := tcp(t, testkit.Dial(t, l.Addr().String(), testkit.Wait))
			up := g.upstream()
			g.relays(next, up)
			if got := g.relayedCount("smf"); got != 1 {
				t.Fatalf("connections_total{relayed} = %v, want 1: the connection after the panic", got)
			}
			if n := strings.Count(buf.String(), "connection path panicked"); n != 1 {
				t.Fatalf("%d panic lines, want 1", n)
			}

			// Both ends close, so the accept loop and the path can be joined.
			_ = next.Close()
			_ = up.Close()
			if err := closeWithin(t, l); err != nil {
				t.Fatalf("Close: %v", err)
			}
			joinWithin(t, l)
		})
	}
}

// startPanickingListener runs an accept loop on a loopback socket whose
// handler closes the connection and panics, on a limiter of the given clock
// (one line per key and minute). It returns the listener, its log and the
// count of connections the handler has ended.
func startPanickingListener(t *testing.T, clock model.Clock, bind string) (*Listener, *logBuffer, *atomic.Int32) {
	t.Helper()
	sock, err := Listen(context.Background(), "127.0.0.1:0", model.KeepaliveLeg{})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	log, buf := newTestLog(slog.LevelDebug)
	ended := new(atomic.Int32)
	handle := func(c *net.TCPConn, _ string) {
		defer ended.Add(1)
		defer func() { _ = c.Close() }()
		panic("boom")
	}
	// The listener deadline is a socket deadline, so the listener's clock
	// reads wall time; only the limiter runs on the given clock.
	o := listenerOptions(sock, model.NewSystemClock(), log, handle)
	o.Bind = bind
	o.Limiter = model.NewLogLimiter(clock, time.Minute)
	l, err := StartListener(o)
	if err != nil {
		_ = sock.Close()
		t.Fatalf("StartListener: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, buf, ended
}

// panicStorm connects n times to l and waits until the handler has ended
// every connection, past the count of before.
func panicStorm(t *testing.T, l *Listener, ended *atomic.Int32, n int) {
	t.Helper()
	want := ended.Load() + int32(n)
	for range n {
		c := testkit.Dial(t, l.Addr().String(), testkit.Wait)
		_ = c.Close()
	}
	deadline := time.Now().Add(testkit.Wait)
	for ended.Load() < want {
		if time.Now().After(deadline) {
			t.Fatalf("%d of %d connections ended after %v", ended.Load(), want, testkit.Wait)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPanicLineIsRateLimitedPerListener(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	l, buf, ended := startPanickingListener(t, clock, bindPlain)

	// A storm inside the window: every connection ends, one line is written.
	// The line of the first panic is out before the others begin: one that is
	// suppressed while that line is being made would be counted in it.
	panicStorm(t, l, ended, 1)
	awaitLog(t, buf, "connection path panicked")
	panicStorm(t, l, ended, 4)
	// The recovered step runs after the handler's own deferred steps; wait
	// for the counter of the suppressed panics before reading the log.
	deadline := time.Now().Add(testkit.Wait)
	for l.suppressed.Load() != 4 {
		if time.Now().After(deadline) {
			t.Fatalf("suppressed = %d, want 4", l.suppressed.Load())
		}
		time.Sleep(time.Millisecond)
	}
	if n := strings.Count(buf.String(), "connection path panicked"); n != 1 {
		t.Fatalf("%d panic lines for 5 panics in one window, want 1: %q", n, buf.String())
	}
	if strings.Contains(buf.String(), "suppressed=") {
		t.Errorf("the first line carries a suppressed count: %q", buf.String())
	}

	// After the window the next panic logs, with the number held back.
	clock.Advance(time.Minute)
	panicStorm(t, l, ended, 1)
	deadline = time.Now().Add(testkit.Wait)
	for strings.Count(buf.String(), "connection path panicked") != 2 {
		if time.Now().After(deadline) {
			t.Fatalf("no second panic line after the window: %q", buf.String())
		}
		time.Sleep(time.Millisecond)
	}
	lines := buf.lines()
	var last string
	for _, ln := range lines {
		if strings.Contains(ln, "connection path panicked") {
			last = ln
		}
	}
	for _, want := range []string{"level=ERROR", "bind=" + bindPlain, "suppressed=4"} {
		if !strings.Contains(last, want) {
			t.Errorf("second panic line %q lacks %q", last, want)
		}
	}
	if got := l.suppressed.Load(); got != 0 {
		t.Errorf("suppressed = %d after the line carried it, want 0", got)
	}
}

func TestPanicStormOnOneListenerDoesNotSilenceAnother(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	a, bufA, endedA := startPanickingListener(t, clock, "127.0.0.1:55001")
	b, bufB, endedB := startPanickingListener(t, clock, "127.0.0.1:55002")
	panicStorm(t, a, endedA, 3)
	awaitLog(t, bufA, "connection path panicked")
	panicStorm(t, b, endedB, 1)
	awaitLog(t, bufB, "bind=127.0.0.1:55002")
	if strings.Contains(bufB.String(), "suppressed=") {
		t.Errorf("the first line of listener b carries a suppressed count: %q", bufB.String())
	}
}

// TestWakeMakesTheLoopReadTheIntervalInForce: a loop that was started with a
// long interval beats at once after Wake, and then at the new interval, which
// it reads from IntervalFunc before every accept (design 7, 8).
func TestWakeMakesTheLoopReadTheIntervalInForce(t *testing.T) {
	sock, err := Listen(context.Background(), "127.0.0.1:0", model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	log, _ := newTestLog(slog.LevelDebug)
	hb := newBeatSignal()
	var interval atomic.Int64
	interval.Store(int64(time.Hour))
	o := listenerOptions(sock, model.NewSystemClock(), log, newServed().handle)
	o.Heartbeat = hb
	o.Interval = 0
	o.IntervalFunc = func() time.Duration { return time.Duration(interval.Load()) }
	l := startTestListener(t, o)
	interval.Store(int64(10 * time.Millisecond))
	l.Wake()
	for i := 0; i < 3; i++ { // the first beat is the wake, the others the new interval
		select {
		case <-hb.beats:
		case <-time.After(testkit.Wait):
			t.Fatalf("beat %d did not come within %v after the wake", i+1, testkit.Wait)
		}
	}
}

// TestAWakeUnderTheLoopsOwnDeadlineIsNotLost: a reload lowers the interval
// and wakes the loop after the loop has read the old interval and before it
// sets its deadline, so the old deadline goes over the wake. The loop reads
// the interval again and sets the new one before it accepts (design 7, 8).
func TestAWakeUnderTheLoopsOwnDeadlineIsNotLost(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	sock := newFakeSocket()
	log, _ := newTestLog(slog.LevelDebug)
	var interval atomic.Int64
	interval.Store(int64(time.Minute))
	deadlines := make(chan time.Time, 16)
	sock.onDeadline = func(d time.Time) {
		interval.Store(int64(2 * time.Second))
		deadlines <- d
	}
	o := listenerOptions(sock, clock, log, newServed().handle)
	o.Interval = 0
	o.IntervalFunc = func() time.Duration { return time.Duration(interval.Load()) }
	startTestListener(t, o)
	for i, want := range []time.Duration{time.Minute, 2 * time.Second} {
		select {
		case d := <-deadlines:
			if !d.Equal(clock.Now().Add(want)) {
				t.Fatalf("deadline %d is %v from now, want %v", i+1, d.Sub(clock.Now()), want)
			}
		case <-time.After(testkit.Wait):
			t.Fatalf("deadline %d was not set within %v: the old one stands over the wake", i+1, testkit.Wait)
		}
	}
}

// TestNewListenerStartsOnlyAtStart: NewListener checks the options and keeps
// the socket; the loop runs from Start, which a reload calls at its commit.
func TestNewListenerStartsOnlyAtStart(t *testing.T) {
	sock, err := Listen(context.Background(), "127.0.0.1:0", model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	log, _ := newTestLog(slog.LevelDebug)
	got := newServed()
	l, err := NewListener(listenerOptions(sock, model.NewSystemClock(), log, got.handle))
	if err != nil {
		t.Fatalf("NewListener: %v", err)
	}
	t.Cleanup(func() {
		_ = l.Close()
		l.Wait()
	})
	l.Start()
	c := testkit.Dial(t, l.Addr().String(), testkit.Wait)
	pc := got.next(t)
	if pc.RemoteAddr().String() != c.LocalAddr().String() {
		t.Fatalf("accepted %s, want %s", pc.RemoteAddr(), c.LocalAddr())
	}
}
