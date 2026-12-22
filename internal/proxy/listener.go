package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// The accept backoff of design 6.2: from 5 ms, doubling, to 1 s (F-G10; the
// same figures as the accept loop of net/http's Server.Serve).
const (
	acceptBackoffMin = 5 * time.Millisecond
	acceptBackoffMax = time.Second
)

// Socket is the listening socket an accept loop runs on. *net.TCPListener
// satisfies it; a test injects a socket that returns errors.
type Socket interface {
	Accept() (net.Conn, error)
	SetDeadline(t time.Time) error
	Close() error
	Addr() net.Addr
}

// Listen binds one bind address (design 6.2, 7 step 2): a net.ListenConfig
// with the keepalive of the client leg, which every accepted connection
// starts with (F-G8), and with MPTCP turned off (F-G9). The backlog is the
// namespace's somaxconn; no sysctl is set (F-L5). The accept loop is started
// apart, with StartListener, so that a reload can bind every new address
// before it commits (design 7).
func Listen(ctx context.Context, bind string, client model.KeepaliveLeg) (*net.TCPListener, error) {
	lc := net.ListenConfig{KeepAliveConfig: KeepAliveConfig(client)}
	lc.SetMultipathTCP(false)
	l, err := lc.Listen(ctx, "tcp", bind)
	if err != nil {
		return nil, fmt.Errorf("proxy: listen on %q: %w; check that the address is local to this host "+
			"and that no other process holds the port", bind, err)
	}
	// The network is "tcp", so the listener is a *net.TCPListener.
	return l.(*net.TCPListener), nil
}

// ListenerOptions are the dependencies of the accept loop of one socket.
type ListenerOptions struct {
	// Socket is the bound socket, from Listen.
	Socket Socket
	// Bind is the bind address as the listener's `bind` has it: the identity
	// of the socket (design 7) and the key of its route table.
	Bind string
	// Clock gives the listener deadline and runs the backoff timer. The
	// deadline is a socket deadline, so the clock must read wall time.
	Clock model.Clock
	// Logger and Limiter write the rate-limited line of an accept error.
	Logger  *slog.Logger
	Limiter model.LogLimiter
	// Heartbeat is the liveness heartbeat of this accept loop (design 8).
	Heartbeat model.Heartbeat
	// Interval is the longest time between two beats without traffic: the
	// accept loop sets it as the listener deadline, so that Accept returns at
	// least once per interval (design 8).
	Interval time.Duration
	// IntervalFunc, when not nil, gives the interval in force and is read
	// before every accept, so that a reload that lowers probes.interval
	// reaches a loop that has been started with the old one (design 7, 8);
	// Interval is then not used. Wake makes the loop read it at once.
	IntervalFunc func() time.Duration
	// Handle runs the connection path of one accepted connection, on a
	// goroutine of its own: Handler.Handle.
	Handle func(conn *net.TCPConn, bind string)
}

// Listener is the accept loop of one listening socket (design 6.2).
type Listener struct {
	sock     Socket
	bind     string
	clock    model.Clock
	log      *slog.Logger
	limiter  model.LogLimiter
	hb       model.Heartbeat
	interval func() time.Duration
	handle   func(conn *net.TCPConn, bind string)

	// done is closed by Close; it ends a backoff wait and the loop.
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
	// loop is closed when the accept loop has ended.
	loop chan struct{}
	// conns counts the connection goroutines the loop started.
	conns sync.WaitGroup
	// suppressed counts the panics of the connection path whose line the
	// limiter held back since the last panic line of this listener.
	suppressed atomic.Int64
}

// StartListener starts the accept loop of a bound socket on a goroutine of
// its own (design 7 step 3) and returns its handle. Close ends the loop and
// Wait joins the connections it started.
func StartListener(o ListenerOptions) (*Listener, error) {
	l, err := NewListener(o)
	if err != nil {
		return nil, err
	}
	l.Start()
	return l, nil
}

// NewListener checks the options and returns a Listener whose loop has not
// started: a reload builds the listeners of its new sockets in its prepare
// step, where an error is still a rejected reload, and starts them with Start
// at the commit, which cannot fail. Close and Wait are for a started
// Listener only.
func NewListener(o ListenerOptions) (*Listener, error) {
	switch {
	case o.Socket == nil:
		return nil, errors.New("proxy: listener: no socket given; pass the result of Listen")
	case o.Bind == "":
		return nil, errors.New("proxy: listener: no bind address given; pass the listener's bind")
	case o.Clock == nil:
		return nil, errors.New("proxy: listener: no clock given; pass model.NewSystemClock()")
	case o.Logger == nil:
		return nil, errors.New("proxy: listener: no logger given; pass the process logger")
	case o.Limiter == nil:
		return nil, errors.New("proxy: listener: no log limiter given; pass model.NewLogLimiter")
	case o.Heartbeat == nil:
		return nil, errors.New("proxy: listener: no heartbeat given; pass model.NewHeartbeat")
	case o.IntervalFunc == nil && o.Interval <= 0:
		return nil, fmt.Errorf("proxy: listener: heartbeat interval %v is not positive; "+
			"pass probes.interval", o.Interval)
	case o.Handle == nil:
		return nil, errors.New("proxy: listener: no connection handler given; pass Handler.Handle")
	}
	l := &Listener{
		sock:     o.Socket,
		bind:     o.Bind,
		clock:    o.Clock,
		log:      o.Logger.With(slog.String("component", logComponent)),
		limiter:  o.Limiter,
		hb:       o.Heartbeat,
		interval: o.IntervalFunc,
		handle:   o.Handle,
		done:     make(chan struct{}),
		loop:     make(chan struct{}),
	}
	if l.interval == nil {
		fixed := o.Interval
		l.interval = func() time.Duration { return fixed }
	}
	return l, nil
}

// Start starts the accept loop, once.
func (l *Listener) Start() { go l.run() }

// Wake ends the accept in progress, if any, so that the loop beats and sets
// its next deadline from the interval in force. A reload calls it after it
// has published a new interval. It does not end the loop and does not touch a
// connection.
func (l *Listener) Wake() {
	// The socket may be closed already; then the loop is ending anyway.
	_ = l.sock.SetDeadline(l.clock.Now())
}

// Bind returns the bind address of the socket.
func (l *Listener) Bind() string { return l.bind }

// Addr returns the address the socket is bound to.
func (l *Listener) Addr() net.Addr { return l.sock.Addr() }

// Heartbeat returns the heartbeat of the accept loop, for /healthz.
func (l *Listener) Heartbeat() model.Heartbeat { return l.hb }

// Close closes the listening socket and returns when the accept loop has
// ended (design 7: a removed bind address; 8 step 3). Established
// connections continue; Wait joins them. A second call returns the same
// result.
func (l *Listener) Close() error {
	l.closeOnce.Do(func() {
		close(l.done)
		if err := l.sock.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			l.closeErr = fmt.Errorf("proxy: close the listening socket of %q: %w", l.bind, err)
		}
	})
	<-l.loop
	return l.closeErr
}

// Wait returns when the accept loop has ended and every connection it
// started has closed. The caller closes the listener first and ends the
// connections through the registry (Wait, CloseAll; design 8 steps 4 and 5).
func (l *Listener) Wait() {
	<-l.loop
	l.conns.Wait()
}

// run is the accept loop (design 6.2). It ends only when the socket is
// closed: on net.ErrClosed, or when Close has run, which is the same event
// seen before the next Accept. Every other error backs off, from 5 ms
// doubling to 1 s, reset by the next accepted connection, and is logged
// rate-limited: under EMFILE or ENFILE Accept returns at once without
// taking the pending connection, so a loop without a pause would spin
// (F-G10). The listener deadline that drives the heartbeat is not an error.
// A socket that reports net.ErrClosed although Close has not run was closed
// outside the proxy: the loop ends as well, and says so at ERROR, since the
// bind address takes no connection from then on (E60).
func (l *Listener) run() {
	defer close(l.loop)
	var delay time.Duration
	for {
		select {
		case <-l.done:
			return
		default:
		}
		conn, err := l.accept()
		// The beat comes from the loop, not from traffic (design 8).
		l.hb.Beat()
		switch {
		case err == nil:
			delay = 0
			l.serve(conn)
		case errors.Is(err, net.ErrClosed):
			select {
			case <-l.done:
			default:
				l.log.LogAttrs(context.Background(), slog.LevelError,
					"listener stopped: its socket was closed outside the proxy",
					slog.String("bind", l.bind))
			}
			return
		case errors.Is(err, os.ErrDeadlineExceeded):
			// The listener deadline: the loop is alive and nothing arrived.
		default:
			delay = nextAcceptBackoff(delay)
			if l.limiter.Allow("accept|" + l.bind) {
				l.log.LogAttrs(context.Background(), slog.LevelWarn, "accept failed",
					slog.String("bind", l.bind),
					slog.String("error", err.Error()),
					slog.Duration("backoff", delay))
			}
			if !l.pause(delay) {
				return
			}
		}
	}
}

// accept sets the listener deadline and accepts one connection. The interval
// is read again after the deadline is set: a reload publishes its interval
// and then calls Wake, which sets the deadline to now, and a loop that had
// read the old interval just before would put the old deadline over the wake.
// If the second read still gives the old interval, the publication and the
// Wake come after this deadline, and the wake stands.
func (l *Listener) accept() (net.Conn, error) {
	for {
		interval := l.interval()
		if err := l.sock.SetDeadline(l.clock.Now().Add(interval)); err != nil {
			return nil, fmt.Errorf("set the accept deadline: %w", err)
		}
		if l.interval() == interval {
			return l.sock.Accept()
		}
	}
}

// serve starts the connection path of one accepted connection on its own
// goroutine (design 6.1). A panic of the path ends in recovered.
func (l *Listener) serve(conn net.Conn) {
	tc, ok := conn.(*net.TCPConn)
	if !ok {
		// The relay runs on raw *net.TCPConn only (F-G1, F-G5).
		_ = conn.Close()
		if l.limiter.Allow("accept-type|" + l.bind) {
			l.log.LogAttrs(context.Background(), slog.LevelError, "accepted connection is not a TCP connection",
				slog.String("bind", l.bind),
				slog.String("type", fmt.Sprintf("%T", conn)))
		}
		return
	}
	l.conns.Add(1)
	go func() {
		defer l.conns.Done()
		defer l.recovered()
		l.handle(tc, l.bind)
	}()
}

// recovered is the deferred step of a connection goroutine that ends a panic
// of the connection path (E60). The path handles the bytes of an untrusted
// client, among others in the TLS stack of the peek, and a panic that left
// the goroutine would end the process and every established connection with
// it. The handler has closed its sockets and given back its registry entry
// and its slots in its own deferred steps; here the panic is logged, with a
// fixed message, and the goroutine ends. The panic value can quote bytes of
// the client, so it is cut like broker text. A bug that every connection
// meets would write one stack per connection, so the line is rate-limited
// per listener: the panics inside the window are counted, and the next line
// carries their number as suppressed.
func (l *Listener) recovered() {
	v := recover()
	if v == nil {
		return
	}
	if !l.limiter.Allow("panic|" + l.bind) {
		l.suppressed.Add(1)
		return
	}
	attrs := []slog.Attr{
		slog.String("bind", l.bind),
		slog.String("panic", model.BrokerText(fmt.Sprint(v))),
		slog.String("stack", string(debug.Stack())),
	}
	if n := l.suppressed.Swap(0); n > 0 {
		attrs = append(attrs, slog.Int64("suppressed", n))
	}
	l.log.LogAttrs(context.Background(), slog.LevelError,
		"connection path panicked: the connection is closed, the proxy goes on", attrs...)
}

// pause waits for the backoff. It reports false when Close ended the wait.
func (l *Listener) pause(d time.Duration) bool {
	t := l.clock.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C():
		return true
	case <-l.done:
		return false
	}
}

// nextAcceptBackoff returns the pause after one more accept error: 5 ms
// after the first, then double the last, at most 1 s (design 6.2).
func nextAcceptBackoff(last time.Duration) time.Duration {
	if last <= 0 {
		return acceptBackoffMin
	}
	if next := 2 * last; next < acceptBackoffMax {
		return next
	}
	return acceptBackoffMax
}
