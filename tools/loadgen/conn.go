package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/validate"
)

// maxAnnounce bounds the line of a backend in announce mode.
const maxAnnounce = 64

// errBadLine is an announce line that is not a node name.
var errBadLine = errors.New("the backend did not send a node name line")

// errNotConfirmed is the text of a confirm-timeout that no error reports.
var errNotConfirmed = errors.New("nothing confirmed the connection within -connect-timeout")

// longAgo is a deadline that has passed; it unblocks a read or a write.
// Socket deadlines are wall-clock time, not the injected clock.
func longAgo() time.Time { return time.Unix(1, 0) }

// endReason says why one connection of a slot ended.
type endReason int

const (
	endRun    endReason = iota // the run is over
	endChurn                   // closed to be opened again at once
	endStorm                   // closed by the storm
	endFailed                  // failed or closed by the far side
)

// stopRequest asks a connection to close.
type stopRequest struct {
	why   endReason
	reset bool
}

// slot is one of the -connections places; it holds one connection at a time.
type slot struct {
	index int

	mu        sync.Mutex
	cur       *session // set while established
	stormed   bool
	recovered bool
	hasStall  bool // still to stall: the first -stall slots, once
}

// stop asks the established connection of the slot, if there is one, to
// close, and reports whether it did. A connection that was asked is no longer
// the slot's, so it is not asked and counted again while it closes. With
// skipStalled a stalled connection is left alone.
func (s *slot) stop(req stopRequest, skipStalled bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cur == nil || (skipStalled && s.cur.stalled.Load()) {
		return false
	}
	s.cur.stopC <- req // the one request this session gets; never blocks
	s.cur = nil
	return true
}

// session is one connection from the dial to its end.
type session struct {
	e    *engine
	raw  tcpConn
	conn net.Conn // raw, or TLS over it

	stopC chan stopRequest
	// readC carries the reader's two messages in order: nil when the
	// connection is confirmed, then the error that ended the reading.
	readC     chan error
	writeDone chan error // nil once received
	quit      chan struct{}
	resume    chan struct{}
	stalled   atomic.Bool
	// echoed is when the newest complete echo arrived, or when the
	// connection was established; in nanoseconds since the run began.
	echoed atomic.Int64
}

// runSlot keeps one connection of the slot open until the run ends.
func (e *engine) runSlot(ctx context.Context, s *slot) {
	var source netip.Addr
	if n := len(e.o.sources); n > 0 {
		source = e.o.sources[(s.index/len(e.o.targets))%n]
	}
	target := s.index
	for {
		why := e.connection(ctx, s, e.o.targets[target%len(e.o.targets)], source)
		var pause time.Duration
		switch why {
		case endRun:
			return
		case endStorm:
			pause = time.Duration(float64(e.o.stormSpread) * float64(s.index) / float64(e.o.connections))
		case endFailed:
			// Dealt out in turn, so that the connections of a target that is
			// gone spread evenly over all of them and not onto its neighbour.
			target = int(e.failovers.Add(1) % uint64(len(e.o.targets)))
			pause = e.o.retryDelay
		}
		if !e.sleep(ctx, pause) {
			return
		}
	}
}

// sleep waits for d on the injected clock; false means the run has ended.
func (e *engine) sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := e.clock.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C():
		return true
	}
}

// open connects and does the TLS handshake. ok is false when there is no
// connection; why then says what to do.
func (e *engine) open(ctx context.Context, target endpoint, source netip.Addr) (s *session, why endReason, ok bool) {
	ctx2, cancel := context.WithTimeout(ctx, e.o.connectTimeout)
	defer cancel()
	e.st.attempts.Add(1)
	start := e.clock.Now()
	raw, err := e.dial(ctx2, source, target.String())
	if err != nil {
		return nil, e.gaveUp(ctx, classifyConnect(err), err), false
	}
	e.st.connect.observe(e.clock.Now().Sub(start))
	var conn net.Conn = raw
	if e.tls != nil {
		tc := tls.Client(raw, serverName(e.tls, e.o.sni, target.host))
		if err := tc.HandshakeContext(ctx2); err != nil {
			_ = raw.Close()
			k := classifyEarly(err)
			if k == errEarly {
				k = errTLS
			}
			return nil, e.gaveUp(ctx, k, err), false
		}
		conn = tc
	}
	return &session{
		e: e, raw: raw, conn: conn,
		stopC:     make(chan stopRequest, 1),
		readC:     make(chan error, 2),
		writeDone: make(chan error, 1),
		quit:      make(chan struct{}),
		resume:    make(chan struct{}),
	}, endRun, true
}

// gaveUp counts a failed attempt, unless the run ended under it.
func (e *engine) gaveUp(ctx context.Context, k errKind, err error) endReason {
	if ctx.Err() != nil {
		return endRun
	}
	e.st.failure(k, err)
	return endFailed
}

// connection runs one connection of a slot and returns why it ended.
func (e *engine) connection(ctx context.Context, s *slot, target endpoint, source netip.Addr) endReason {
	start := e.clock.Now()
	c, why, ok := e.open(ctx, target, source)
	if !ok {
		return why
	}
	defer func() { _ = c.raw.Close() }()

	var established bool
	var stallAt time.Time
	var confirmC, settleC, stallC <-chan time.Time
	var timers []interface{ Stop() bool }
	after := func(d time.Duration) <-chan time.Time {
		t := e.clock.NewTimer(d)
		timers = append(timers, t)
		return t.C()
	}
	defer func() {
		for _, t := range timers {
			t.Stop()
		}
		if established {
			s.mu.Lock()
			s.cur = nil
			s.mu.Unlock()
			e.st.open.Add(-1)
		}
	}()
	establish := func() {
		established, confirmC, settleC = true, nil, nil
		// The wait for the confirmation is over.
		for _, t := range timers {
			t.Stop()
		}
		timers = nil
		now := e.clock.Now()
		c.echoed.Store(int64(now.Sub(e.start)))
		// The slot is stoppable before anyone hears of the connection.
		s.mu.Lock()
		s.cur = c
		if s.stormed && !s.recovered {
			s.recovered = true
			e.st.recover(now)
		}
		if s.hasStall {
			stallC = after(e.o.stallAfter)
		}
		s.mu.Unlock()
		e.st.connected(now.Sub(start))
	}

	go c.read()
	go c.write()
	switch {
	case e.tls != nil && e.o.expect != expectAnnounce:
		establish() // the handshake already came through the proxy
	case e.o.expect == expectNone:
		settleC = after(e.o.settle)
	default:
		// What is left of the limit; nothing left fires at once.
		confirmC = after(e.o.connectTimeout - e.clock.Now().Sub(start))
	}

	var writeErr error
	for {
		select {
		case <-ctx.Done():
			c.hangUp(false)
			return endRun
		case req := <-c.stopC:
			c.hangUp(req.reset)
			return req.why
		case <-settleC:
			establish()
		case <-confirmC:
			c.hangUp(true)
			e.st.failure(errConfirmTimeout, errNotConfirmed)
			return endFailed
		case <-stallC:
			// Used up only now: a connection that ends earlier leaves the
			// stall to the next one of the slot.
			s.mu.Lock()
			s.hasStall = false
			s.mu.Unlock()
			c.stalled.Store(true)
			stallAt = e.clock.Now()
			e.st.stalled.Add(1)
			e.st.notify(eventStalled, e.st.stalled.Load())
		case writeErr = <-c.writeDone:
			c.writeDone = nil
			if c.stalled.Load() {
				close(c.resume)
				_ = c.raw.Close()
				c.awaitReader()
				return e.wasCut(stallAt)
			}
			// The socket is dead; give the reader time to say how.
			_ = c.raw.SetReadDeadline(time.Now().Add(e.closeWait))
		case readErr := <-c.readC:
			if readErr == nil { // confirmed
				if !established {
					establish()
				}
				continue
			}
			writeErr = c.stopWriter(writeErr)
			close(c.resume)
			err := ending(readErr, writeErr)
			switch {
			case c.stalled.Load():
				return e.wasCut(stallAt)
			case established:
				e.st.loss(classifyLost(err), err, e.clock.Now())
			case errors.Is(err, errBadLine):
				e.st.failure(errBadAnnounce, err)
			default:
				e.st.failure(classifyEarly(err), err)
			}
			return endFailed
		}
	}
}

// wasCut records a stalled connection that the far side ended.
func (e *engine) wasCut(since time.Time) endReason {
	e.st.cut.observe(e.clock.Now().Sub(since))
	e.st.notify(eventStallCut, e.st.stallCut.Add(1))
	return endFailed
}

// stopWriter ends the writer and returns its error; have is the error it
// already reported.
func (c *session) stopWriter(have error) error {
	close(c.quit)
	_ = c.raw.SetWriteDeadline(longAgo())
	if c.writeDone == nil {
		return have
	}
	return <-c.writeDone
}

// hangUp closes the connection from this side. A reset drops it with
// SetLinger(0); otherwise it sends FIN and reads to the end, so that unread
// data does not turn the close into a reset.
func (c *session) hangUp(reset bool) {
	_ = c.stopWriter(nil)
	close(c.resume)
	if reset {
		_ = c.raw.SetLinger(0)
		_ = c.raw.Close()
		c.awaitReader()
		return
	}
	_ = c.raw.SetDeadline(time.Now().Add(c.e.closeWait))
	if tc, ok := c.conn.(*tls.Conn); ok {
		_ = tc.CloseWrite() // close_notify
	}
	_ = c.raw.CloseWrite()
	c.awaitReader()
}

// awaitReader waits for the reader's last message.
func (c *session) awaitReader() {
	for <-c.readC == nil {
	}
}

// read consumes what the far side sends until the connection ends.
func (c *session) read() {
	e := c.e
	buf := make([]byte, max(e.o.msgSize, maxAnnounce))
	if e.o.expect == expectAnnounce {
		if err := c.readAnnounce(buf[:maxAnnounce]); err != nil {
			c.readC <- err
			return
		}
	}
	buf = buf[:e.o.msgSize]
	off, told := 0, e.o.expect == expectAnnounce
	for {
		if c.stalled.Load() {
			<-c.resume
		}
		n, err := c.conn.Read(buf[off:])
		if n > 0 && !told {
			told = true
			c.readC <- nil
		}
		off += n
		if off == len(buf) {
			off = 0
			if e.o.expect == expectEcho {
				sent := time.Duration(binary.BigEndian.Uint64(buf))
				// The clock is read before the check, so that an echo read
				// before the stall is never charged with it. What is read
				// after it is the tool's own pause, not latency.
				now := e.clock.Now().Sub(e.start)
				c.echoed.Store(int64(now))
				if !c.stalled.Load() {
					e.st.echo.observe(now - sent)
				}
				e.st.notify(eventEcho, e.st.echoes.Add(1))
			}
		}
		if err != nil {
			c.readC <- err
			return
		}
	}
}

// readAnnounce reads the node name line and counts the node.
func (c *session) readAnnounce(line []byte) error {
	n := 0
	for {
		m, err := c.conn.Read(line[n:])
		n += m
		if i := bytes.IndexByte(line[:n], '\n'); i >= 0 {
			name := string(line[:i])
			if validate.Name("announce", name) != nil {
				return errBadLine
			}
			c.e.st.node(name, c.e.clock.Now())
			c.readC <- nil
			return nil
		}
		if err != nil {
			return err
		}
		if n == len(line) {
			return errBadLine
		}
	}
}

// write sends the messages: with -expect echo one at once, then one every
// -msg-interval. It reports an error, or nil when told to quit.
func (c *session) write() {
	e := c.e
	msg := make([]byte, e.o.msgSize)
	send := func() error {
		binary.BigEndian.PutUint64(msg, uint64(e.clock.Now().Sub(e.start)))
		if _, err := c.conn.Write(msg); err != nil {
			return err
		}
		e.st.notify(eventSent, e.st.sent.Add(1))
		return nil
	}
	var tick <-chan time.Time
	if e.o.msgInterval > 0 {
		t := e.clock.NewTicker(e.o.msgInterval)
		defer t.Stop()
		tick = t.C()
	}
	var err error
	if e.o.expect == expectEcho {
		err = send()
	}
	for err == nil {
		select {
		case <-c.quit:
			c.writeDone <- nil
			return
		case <-tick:
			err = send()
		}
	}
	c.writeDone <- err
}
