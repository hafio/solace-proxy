package proxy

import (
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// halfClose is the half-close timeout of the tests; it runs on the fake
// clock.
const halfClose = 60 * time.Second

// rig is the four ends of one proxied connection on loopback sockets.
type rig struct {
	// client and upstream are the ends the client and the broker hold.
	client, upstream *net.TCPConn
	// pc and pu are the proxy's ends of the client leg and the upstream leg.
	pc, pu *net.TCPConn
}

func newRig(t *testing.T) *rig {
	t.Helper()
	c, pc := testkit.Pair(t)
	pu, u := testkit.Pair(t)
	return &rig{client: tcp(t, c), upstream: tcp(t, u), pc: tcp(t, pc), pu: tcp(t, pu)}
}

// tcp returns c as the raw TCP connection the relay takes.
func tcp(t *testing.T, c net.Conn) *net.TCPConn {
	t.Helper()
	tc, ok := c.(*net.TCPConn)
	if !ok {
		t.Fatalf("connection is %T, want *net.TCPConn", c)
	}
	return tc
}

// notifyClock is the fake clock that also reports every timer and ticker a
// goroutine creates, so a test knows that the timer is armed before it
// advances the clock, without polling.
type notifyClock struct {
	*testkit.FakeClock
	armed chan time.Duration
}

func newNotifyClock() *notifyClock {
	return &notifyClock{FakeClock: testkit.NewFakeClock(time.Time{}), armed: make(chan time.Duration, 64)}
}

func (c *notifyClock) NewTimer(d time.Duration) model.Timer {
	t := c.FakeClock.NewTimer(d)
	c.armed <- d
	return t
}

func (c *notifyClock) NewTicker(d time.Duration) model.Ticker {
	t := c.FakeClock.NewTicker(d)
	c.armed <- d
	return t
}

// awaitArmed returns the duration of the next timer or ticker created on
// the clock.
func awaitArmed(t *testing.T, c *notifyClock) time.Duration {
	t.Helper()
	select {
	case d := <-c.armed:
		return d
	case <-time.After(testkit.Wait):
		t.Fatalf("no timer or ticker was created within %v", testkit.Wait)
		return 0
	}
}

func newTestRelayer(t *testing.T, clock model.Clock, cp CopyFunc) *Relayer {
	t.Helper()
	r, err := NewRelayer(RelayOptions{Clock: clock, HalfCloseTimeout: halfClose, Copy: cp})
	if err != nil {
		t.Fatalf("NewRelayer: %v", err)
	}
	return r
}

// startRelay runs the relay of the rig on a goroutine of its own, with
// nothing that stops it from outside.
func startRelay(r *Relayer, g *rig, preface []byte, deadline time.Time) <-chan RelayResult {
	return startStoppable(r, g, preface, deadline, nil)
}

// startStoppable is startRelay with a stop handle.
func startStoppable(r *Relayer, g *rig, preface []byte, deadline time.Time, stop *Stopper) <-chan RelayResult {
	out := make(chan RelayResult, 1)
	go func() { out <- r.Relay(g.pc, g.pu, preface, deadline, stop) }()
	return out
}

// attached returns the stop handle of the rig with both legs attached, as
// the accept path leaves it after the dial.
func attached(g *rig) *Stopper {
	s := NewStopper(g.pc)
	s.SetUpstream(g.pu)
	return s
}

// result waits for the relay to return.
func result(t *testing.T, ch <-chan RelayResult) RelayResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(testkit.Wait):
		t.Fatalf("the relay did not return within %v", testkit.Wait)
		return RelayResult{}
	}
}

// fillUntilBlocked writes to c until a write times out, which means that the
// send buffer of c and the receive buffer of its peer are full and that the
// peer does not read. It fails when 64 MiB were accepted without a block. The
// write deadline of c is cleared at the end.
func fillUntilBlocked(t *testing.T, c *net.TCPConn) {
	t.Helper()
	chunk := make([]byte, 64<<10)
	for sent := 0; sent < 64<<20; {
		if err := c.SetWriteDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
			t.Fatalf("set write deadline: %v", err)
		}
		n, err := c.Write(chunk)
		sent += n
		if errors.Is(err, os.ErrDeadlineExceeded) {
			if err := c.SetWriteDeadline(time.Time{}); err != nil {
				t.Fatalf("clear write deadline: %v", err)
			}
			return
		}
		if err != nil {
			t.Fatalf("fill the socket: %v", err)
		}
	}
	t.Fatalf("the socket accepted 64 MiB without a write blocking")
}

func write(t *testing.T, c *net.TCPConn, s string) {
	t.Helper()
	if err := c.SetWriteDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set write deadline: %v", err)
	}
	if _, err := c.Write([]byte(s)); err != nil {
		t.Fatalf("write %q: %v", s, err)
	}
}

func read(t *testing.T, c *net.TCPConn, n int) string {
	t.Helper()
	return string(testkit.ReadFull(t, c, n, testkit.Wait))
}

// closeWrite sends a FIN and keeps the read side open.
func closeWrite(t *testing.T, c *net.TCPConn) {
	t.Helper()
	if err := c.CloseWrite(); err != nil {
		t.Fatalf("close write: %v", err)
	}
}

// abort closes c with a reset (design 12).
func abort(t *testing.T, c *net.TCPConn) {
	t.Helper()
	if err := c.SetLinger(0); err != nil {
		t.Fatalf("set linger: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// pattern returns n bytes that differ from one position to the next, so a
// test notices bytes that are lost, repeated or out of order.
func pattern(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + i>>8)
	}
	return b
}
