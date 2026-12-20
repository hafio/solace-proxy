// Package proxy is the data plane (design 6): the listeners and their accept
// loops, the connection path with the source allow-list, the SNI peek, the
// route tables and the dial, the relay of one connection, the socket options
// of its two legs, the classification of socket errors and the registry
// with its connection caps. It imports only internal/model (design 11).
package proxy

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// CloseReason says how a relayed connection ended. It is the close reason of
// the connection log line (design 9) and never a metric label.
type CloseReason string

const (
	// CloseClient: both directions ended cleanly and the client's end of
	// stream came first.
	CloseClient CloseReason = "client-closed"
	// CloseUpstream: both directions ended cleanly and the upstream's end of
	// stream came first.
	CloseUpstream CloseReason = "upstream-closed"
	// CloseReset: a copy failed with a connection reset (IsReset). A copy
	// error does not say which leg failed (F-G7).
	CloseReset CloseReason = "reset"
	// CloseError: a copy, or passing a half close on, failed with any other
	// error, for example the timeout of TCP_USER_TIMEOUT (F-L14).
	CloseError CloseReason = "error"
	// CloseHalfCloseTimeout: one direction ended cleanly and the other did
	// not end within half_close_timeout (design 6.4, E8).
	CloseHalfCloseTimeout CloseReason = "half-close-timeout"
	// ClosePrefaceFailed: the peeked bytes could not be written to the
	// upstream within their deadline (design 6.1, 6.3).
	ClosePrefaceFailed CloseReason = "preface-failed"
	// CloseProxy: the proxy ended the connection from outside the relay: a
	// Stopper stopped it (shutdown, design 8 step 5), or a socket was closed.
	CloseProxy CloseReason = "proxy-closed"
)

func (r CloseReason) String() string { return string(r) }

// AllCloseReasons lists the close reasons.
func AllCloseReasons() []CloseReason {
	return []CloseReason{
		CloseClient, CloseUpstream, CloseReset, CloseError,
		CloseHalfCloseTimeout, ClosePrefaceFailed, CloseProxy,
	}
}

// CopyFunc is the copy step of one direction: it copies from src to dst
// until src ends (nil) or something fails, and returns the bytes written.
// Both ends are raw *net.TCPConn, so no wrapper type can reach the copy and
// lose splice (F-G1, F-G5). It is a function value so that the step can be
// swapped (WO-19).
type CopyFunc func(dst, src *net.TCPConn) (int64, error)

// streamCopy is the default copy step: io.Copy on the raw connections, which
// is splice on Linux and a 32 KiB buffer elsewhere (F-G1, F-G2, F-G4).
func streamCopy(dst, src *net.TCPConn) (int64, error) {
	return io.Copy(dst, src)
}

// RelayOptions are the dependencies of a Relayer.
type RelayOptions struct {
	// Clock runs the half-close timer.
	Clock model.Clock
	// HalfCloseTimeout is limits.half_close_timeout: how long the second
	// direction may run after the first one ended cleanly (design 6.4).
	HalfCloseTimeout time.Duration
	// Copy is the copy step; nil means io.Copy on the raw connections.
	Copy CopyFunc
}

// RelayResult is what a relay reports when the connection has closed.
type RelayResult struct {
	// ToUpstream and ToClient are the bytes copied in each direction: the
	// return values of the copy step (design 6.4). The preface is not part of
	// ToUpstream.
	ToUpstream int64
	ToClient   int64
	// Preface is the number of preface bytes written to the upstream.
	Preface int
	// Reason is how the connection ended.
	Reason CloseReason
	// Err is the failure behind CloseReset, CloseError and ClosePrefaceFailed;
	// nil for the other reasons.
	Err error
}

// Relayer relays connections (design 6.4). It holds no state of its own, so
// one value serves every connection.
type Relayer struct {
	clock     model.Clock
	halfClose time.Duration
	copy      CopyFunc
}

// NewRelayer returns a Relayer. It fails when the clock is missing or the
// half-close timeout is not positive: without the timer a half-closed leg
// would hold its descriptors for ever (E8).
func NewRelayer(o RelayOptions) (*Relayer, error) {
	if o.Clock == nil {
		return nil, errors.New("proxy: relay: no clock given; pass model.NewSystemClock()")
	}
	if o.HalfCloseTimeout <= 0 {
		return nil, fmt.Errorf("proxy: relay: half-close timeout %v is not positive; "+
			"pass limits.half_close_timeout (1s to 10m)", o.HalfCloseTimeout)
	}
	cp := o.Copy
	if cp == nil {
		cp = streamCopy
	}
	return &Relayer{clock: o.Clock, halfClose: o.HalfCloseTimeout, copy: cp}, nil
}

// direction is one copy direction; it indexes the per-direction state.
type direction int

const (
	toUpstream direction = iota
	toClient
)

func (d direction) other() direction { return 1 - d }

// peer names the leg a direction writes to.
func (d direction) peer() string {
	if d == toUpstream {
		return "upstream"
	}
	return "client"
}

// Stopper is the stop handle of one connection: what the registry's close
// function calls at shutdown (design 8 step 5). A stop does not close a
// socket. It sets a read deadline in the past on both legs, so each copy
// direction ends at a clean point, after it has written what it had read.
// During the handshake the same stop ends the peek and the dial (E60): the
// read deadlines of the peek go through SetReadDeadline, which never
// replaces the deadline of a stop, and the dial registers the cancel of its
// context with OnStop.
type Stopper struct {
	stopped atomic.Bool
	// mu guards upstream and onStop, and orders SetUpstream, SetReadDeadline
	// and OnStop against Stop.
	mu       sync.Mutex
	client   *net.TCPConn
	upstream *net.TCPConn
	// onStop is what a stop runs besides setting the deadlines: the cancel
	// of a dial in flight. It is nil outside the dial.
	onStop func()
}

// NewStopper returns the stop handle of a connection that has only its
// client leg so far.
func NewStopper(client *net.TCPConn) *Stopper {
	return &Stopper{client: client}
}

// SetUpstream attaches the upstream leg once it is dialled. When the
// connection is stopped already, the stop reaches the new leg at once.
func (s *Stopper) SetUpstream(up *net.TCPConn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.upstream = up
	if s.stopped.Load() {
		stopReads(up)
	}
}

// SetReadDeadline sets a read deadline of the handshake on the client leg:
// the deadline of the peek and the call that clears it (design 6.3). It
// takes the lock of Stop, so the two cannot cross: once the connection is
// stopped the call changes nothing and reports no error, and the deadline of
// the stop stays in place whichever of the two came first (E60). The relay
// does not use it: it clears the deadlines itself and reads the flag after
// that.
func (s *Stopper) SetReadDeadline(t time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped.Load() {
		return nil
	}
	return s.client.SetReadDeadline(t)
}

// OnStop registers fn, which a stop runs once; nil clears it. When the
// connection is stopped already, fn runs at once. fn runs under the lock of
// the Stopper, so it must not block and must not call the Stopper. The
// accept path registers the cancel of the dial's context for the time of the
// dial, so a stop ends a dial in flight without a goroutine per connection
// (E60).
func (s *Stopper) OnStop(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn != nil && s.stopped.Load() {
		fn()
		return
	}
	s.onStop = fn
}

// Stop stops the connection; a second call changes nothing. The flag is set
// first and the deadlines after it: Relay relies on that order, and so does
// the dial, which reads the flag to tell a dial the stop cancelled.
func (s *Stopper) Stop() {
	s.stopped.Store(true)
	s.mu.Lock()
	defer s.mu.Unlock()
	stopReads(s.client)
	stopReads(s.upstream)
	if s.onStop != nil {
		s.onStop()
		s.onStop = nil
	}
}

// Stopped reports whether Stop was called.
func (s *Stopper) Stopped() bool { return s.stopped.Load() }

// stopReads makes every read of c fail from now on; nil is a leg that is
// not attached yet. The error of a closed socket says that there is nothing
// left to stop.
func stopReads(c *net.TCPConn) {
	if c == nil {
		return
	}
	_ = c.SetReadDeadline(time.Unix(1, 0))
}

// stopGuard is the client connection as the peek gets it: the raw
// connection, with every read deadline call sent through the Stopper, so
// that a deadline of the handshake never replaces the one of a stop (E60).
// Only the handshake uses it; the relay runs on the raw connection (F-G5).
type stopGuard struct {
	*net.TCPConn
	stop *Stopper
}

// SetReadDeadline asks the Stopper instead of the connection.
func (g stopGuard) SetReadDeadline(t time.Time) error {
	return g.stop.SetReadDeadline(t)
}

// Relay runs the relay of one connection and returns when both sockets are
// closed (design 6.1, 6.4):
//
//   - The preface, the bytes the SNI peek recorded, is written to the
//     upstream first, under deadline as the write deadline; the caller passes
//     its absolute handshake deadline (6.1, F-G5). A preface without a
//     deadline is refused. Then every deadline of both sockets is cleared.
//   - Each direction is copied by the copy step, one on the calling goroutine
//     and one on a second goroutine (6.1).
//   - A copy that ends cleanly half-closes the other leg and starts the
//     half-close timer; any copy error closes both legs abortively; the
//     sockets close when both directions ended, or abortively when the timer
//     fires (6.4, F-G7).
//   - A stop (stop.Stop, the registry's close function at shutdown; nil
//     means that nothing stops the relay from outside) ends each direction
//     at its next read: the direction has then written everything it read,
//     because a copy cycle finishes its write before the next read. When
//     both directions have ended, both legs are half-closed and then closed
//     without a linger setting, so each peer gets a FIN after the last
//     relayed byte (design 8 step 5). What remains: bytes a peer sends after
//     the stop are not relayed, and a leg that still holds such unread bytes
//     when it is closed may see a reset after the FIN; a direction that is
//     blocked writing to a peer that does not read ends only with the user
//     timeout, with the peer, or with the process.
//   - A socket closed from outside ends the relay with a close of both legs
//     without a linger setting.
//
// The relay takes and passes only *net.TCPConn.
func (r *Relayer) Relay(client, upstream *net.TCPConn, preface []byte, deadline time.Time, stop *Stopper) RelayResult {
	s := &session{r: r}
	s.dst[toUpstream], s.dst[toClient] = upstream, client
	s.fin[toUpstream], s.fin[toClient] = make(chan struct{}), make(chan struct{})
	if s.start(preface, deadline, stop) {
		go s.run(toClient)
		s.run(toUpstream)
		<-s.fin[toClient]
	}
	// Both directions ended, or none began. After a clean end or a stop this
	// is the graceful close: a FIN on each leg, then the close. After an
	// abort the sockets are closed already and it does nothing.
	for _, c := range s.dst {
		_ = c.CloseWrite()
		_ = c.Close()
	}
	return RelayResult{
		ToUpstream: s.n[toUpstream],
		ToClient:   s.n[toClient],
		Preface:    s.preface,
		Reason:     s.reason,
		Err:        s.err,
	}
}

// ending is what decide does with the sockets.
type ending int

const (
	// endAbort closes both legs with SetLinger(0): a reset (design 12).
	endAbort ending = iota
	// endClose closes both legs without a linger setting.
	endClose
	// endStop closes nothing: it stops the reads of both legs, so that the
	// other direction ends at its clean point too, also when the Stopper
	// does not hold the upstream leg.
	endStop
)

// session is the state of one relayed connection.
type session struct {
	r *Relayer
	// dst is the socket each direction writes to; it reads from the other.
	dst [2]*net.TCPConn
	// fin is closed when the direction has ended and done its part.
	fin [2]chan struct{}
	// n is written by the goroutine of the direction and read after its fin.
	n       [2]int64
	preface int

	mu sync.Mutex
	// decided is set once the end of the connection is known; what happens
	// later (the other copy failing on a closed socket) changes nothing.
	decided bool
	// half is set when one direction ended cleanly; first is that direction.
	half   bool
	first  direction
	reason CloseReason
	err    error
}

// start writes the preface and clears the deadlines. It reports whether the
// copy may begin.
func (s *session) start(preface []byte, deadline time.Time, stop *Stopper) bool {
	up := s.dst[toUpstream]
	if len(preface) > 0 {
		if deadline.IsZero() {
			s.decide(ClosePrefaceFailed, fmt.Errorf("relay: write the %d-byte preface to the upstream: "+
				"no write deadline given; pass the handshake deadline", len(preface)), endAbort)
			return false
		}
		if err := up.SetWriteDeadline(deadline); err != nil {
			s.failPreface(fmt.Errorf("relay: set the write deadline of the preface: %w", err))
			return false
		}
		n, err := up.Write(preface)
		s.preface = n
		if err != nil {
			hint := "the node closed or reset the connection during the preface"
			if errors.Is(err, os.ErrDeadlineExceeded) {
				hint = "the node did not take the bytes before the handshake deadline, check the node or raise " +
					"limits.handshake_timeout"
			}
			s.failPreface(fmt.Errorf("relay: write the preface to the upstream: wrote %d of %d bytes: %w; %s",
				n, len(preface), err, hint))
			return false
		}
	}
	// Every deadline of the handshake is cleared, so that an idle connection
	// is never cut by one (design 6.1, 6.4: no idle timeout).
	for _, c := range s.dst {
		if err := c.SetDeadline(time.Time{}); err != nil {
			s.fail(fmt.Errorf("relay: clear the deadlines before the copy: %w", err))
			return false
		}
	}
	// A stop can never be lost here. Stop sets its flag before it sets the
	// read deadlines. So either the flag was set before this check and the
	// check sees it, or the flag, and with it the deadlines, came after the
	// clearing above and the copy sees the deadline.
	if stop != nil && stop.Stopped() {
		s.decide(CloseProxy, nil, endStop)
		return false
	}
	return true
}

// run copies one direction and acts on how it ended.
func (s *session) run(d direction) {
	defer close(s.fin[d])
	dst, src := s.dst[d], s.dst[d.other()]
	n, err := s.r.copy(dst, src)
	s.n[d] = n
	if err != nil {
		s.fail(fmt.Errorf("relay: copy to the %s after %d bytes: %w", d.peer(), n, err))
		return
	}
	if !s.cleanEnd(d) {
		return
	}
	// The first clean end: pass the half close on and bound the rest of the
	// connection (design 6.4, F-G7).
	if err := dst.CloseWrite(); err != nil {
		err = fmt.Errorf("relay: half-close the %s: %w", d.peer(), err)
		if resetBeforeHalfClose(err) {
			s.decide(CloseReset, err, endAbort)
			return
		}
		s.fail(err)
		return
	}
	t := s.r.clock.NewTimer(s.r.halfClose)
	defer t.Stop()
	select {
	case <-s.fin[d.other()]:
	case <-t.C():
		s.decide(CloseHalfCloseTimeout, nil, endAbort)
	}
}

// cleanEnd records that direction d ended cleanly. It reports whether d is
// the first direction to end and the connection is still undecided; the
// second clean end decides the connection, named after the side whose end of
// stream came first.
func (s *session) cleanEnd(d direction) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.decided {
		return false
	}
	if !s.half {
		s.half, s.first = true, d
		return true
	}
	s.decided = true
	s.reason = CloseUpstream
	if s.first == toUpstream {
		// The copy to the upstream ended first: the client closed.
		s.reason = CloseClient
	}
	return false
}

// fail decides the connection on a copy error: both legs close abortively,
// unless the error says that the proxy itself ended the connection.
func (s *session) fail(err error) {
	switch {
	case errors.Is(err, os.ErrDeadlineExceeded):
		// The relay sets no deadline during the copy, so this is the read
		// deadline of a stop. The sockets stay open: the other direction ends
		// on its own deadline once it has written what it read.
		s.decide(CloseProxy, nil, endStop)
	case errors.Is(err, net.ErrClosed):
		// Only the relay closes these sockets, and only once the connection
		// is decided: this one was closed from outside.
		s.decide(CloseProxy, nil, endClose)
	case IsReset(err):
		s.decide(CloseReset, err, endAbort)
	default:
		s.decide(CloseError, err, endAbort)
	}
}

// failPreface is fail for the preface: every failure but the proxy's own
// close is a preface failure.
func (s *session) failPreface(err error) {
	if errors.Is(err, net.ErrClosed) {
		s.decide(CloseProxy, nil, endClose)
		return
	}
	s.decide(ClosePrefaceFailed, err, endAbort)
}

// decide sets the reason once and ends the sockets as how says. A later
// call does nothing.
func (s *session) decide(reason CloseReason, err error, how ending) {
	s.mu.Lock()
	if s.decided {
		s.mu.Unlock()
		return
	}
	s.decided, s.reason, s.err = true, reason, err
	s.mu.Unlock()
	for _, c := range s.dst {
		// The errors say that the socket is closed already.
		switch how {
		case endAbort:
			_ = c.SetLinger(0)
			_ = c.Close()
		case endClose:
			_ = c.Close()
		case endStop:
			stopReads(c)
		}
	}
}
