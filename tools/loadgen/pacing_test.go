package main

import (
	"context"
	"io"
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// closeSpy tells when the first connection sends its FIN.
type closeSpy struct {
	tcpConn
	once *sync.Once
	then func()
}

func (c *closeSpy) CloseWrite() error {
	c.once.Do(c.then)
	return c.tcpConn.CloseWrite()
}

func TestOpenAtEndIsReadBeforeAnInterruptClosesAnything(t *testing.T) {
	// The engine loop is held in the hook of its storm while the context is
	// cancelled, so that it cannot read open_at_end before a connection that
	// ends with the context has begun to close.
	ev := newEvents()
	gate := make(chan struct{})
	release := sync.OnceFunc(func() { close(gate) })
	st := newStats(func(name string, n int64) {
		ev.note(name, n)
		if name == eventStormed {
			<-gate
		}
	})
	var once sync.Once
	atFirstClose := make(chan int64, 1)
	dial := wrapDial(systemDial, func(c tcpConn) tcpConn {
		return &closeSpy{tcpConn: c, once: &once, then: func() { atFirstClose <- st.openAtEnd.Load() }}
	})
	o := options{
		targets: []endpoint{hostPort(t, serve(t, echoAll))}, connections: 1, expect: expectEcho, msgSize: 16,
		duration: time.Hour, connectTimeout: time.Minute, retryDelay: time.Second,
		stormAt: time.Second, stormClose: closeReset, // a reset never calls CloseWrite
	}
	t.Cleanup(release)
	clock := testkit.NewFakeClock(time.Time{})
	e := newEngine(o, clock, dial, nil, st, 5*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan bool, 1)
	go func() { done <- e.run(ctx) }()
	ev.wait(t, eventEstablished, 1)
	clock.Advance(time.Second)
	ev.wait(t, eventEstablished, 2) // opened again at once: no -storm-spread
	cancel()
	select {
	case got := <-atFirstClose:
		t.Fatalf("a connection closed before open_at_end was read; it was %d", got)
	case <-time.After(100 * time.Millisecond):
	}
	release()
	if !<-done {
		t.Fatal("not reported as interrupted")
	}
	if got := <-atFirstClose; got != 1 {
		t.Fatalf("open_at_end was %d when the first connection closed, want 1", got)
	}
}

func TestRunRampsAtItsRate(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "100", "-ramp", "10", "-msg-interval", "0", "-connect-timeout", "5m")
	r.ev.wait(t, eventEstablished, 1)
	// The end of the run, the sample ticker and the wait for the second slot.
	waitFor(t, "the ramp to wait", func() bool { return clock.Pending() == 3 })
	clock.Advance(time.Second)
	r.ev.wait(t, eventEstablished, 11)
	rep := r.stop(t, exitOK)
	if rep.Connections.Attempts != 11 {
		t.Fatalf("attempts %d after one second at 10 a second", rep.Connections.Attempts)
	}
}

func TestRunSpreadsTheReconnectsAfterAStorm(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "100", "-ramp", "0", "-msg-interval", "0",
		"-storm-at", "1h", "-storm-spread", "10s", "-duration", "2h", "-connect-timeout", "5m")
	r.ev.wait(t, eventEstablished, 100)
	clock.Advance(time.Hour)
	r.ev.wait(t, eventStormed, 100)
	r.ev.wait(t, eventEstablished, 101) // slot 0 does not pause
	// The end of the run, the sample ticker and 99 pauses.
	waitFor(t, "every pause armed", func() bool { return clock.Pending() == 101 })
	clock.Advance(5 * time.Second) // slots 1 to 50
	r.ev.wait(t, eventEstablished, 151)
	rep := r.stop(t, exitOK)
	if rep.Connections.Established != 151 {
		t.Fatalf("established %d halfway through the spread", rep.Connections.Established)
	}
}

// The time of a cut runs from the stall, not from the connection's start.
func TestRunTimesTheCutFromTheStall(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	cut := make(chan struct{})
	addr := serve(t, func(c *net.TCPConn) {
		buf := make([]byte, 256)
		if _, err := c.Read(buf); err != nil {
			return
		}
		_, _ = c.Write(buf[:1])
		<-cut
		reset(c)
	})
	t.Cleanup(func() { close(cut) })
	calls := make(chan struct{}, 100)
	r := startRun(t, func(e *env) {
		e.clock = clock
		e.dial = wrapDial(e.dial, func(c tcpConn) tcpConn { return &readCalls{tcpConn: c, calls: calls} })
	}, "-target", addr, "-connections", "1", "-msg-interval", "1h", "-stall", "1", "-stall-after", "1s",
		"-connect-timeout", "5m", "-duration", "2h")
	r.ev.wait(t, eventEstablished, 1)
	<-calls // the read that got the byte
	<-calls // the reader waits for more
	clock.Advance(time.Second)
	r.ev.wait(t, eventStalled, 1)
	clock.Advance(12 * time.Second)
	cut <- struct{}{}
	r.ev.wait(t, eventStallCut, 1)
	rep := r.stop(t, exitOK)
	if rep.Stall.ToCut.Min != 12000 {
		t.Fatalf("cut after %v ms, want 12000", rep.Stall.ToCut.Min)
	}
}

func TestRunStallsTheNextConnectionWhenTheFirstEndsEarly(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "1", "-msg-interval", "1h", "-stall", "1", "-stall-after", "5s",
		"-storm-at", "1s", "-duration", "2h", "-connect-timeout", "5m")
	r.ev.wait(t, eventEstablished, 1)
	clock.Advance(time.Second)
	r.ev.wait(t, eventEstablished, 2)
	clock.Advance(5 * time.Second)
	r.ev.wait(t, eventStalled, 1)
	rep := r.stop(t, exitOK)
	if rep.Stall.Stalled != 1 {
		t.Fatalf("stall %+v", rep.Stall)
	}
}

func TestRunLeavesDrainedEchoesOutOfTheLatency(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "1", "-msg-interval", "1s", "-stall", "1", "-stall-after", "1s",
		"-duration", "2h", "-connect-timeout", "5m")
	r.ev.wait(t, eventEstablished, 1)
	r.ev.wait(t, eventEcho, 1)
	clock.Advance(time.Second)
	r.ev.wait(t, eventStalled, 1)
	// A message stamped after the stall waits behind the stalled reader, so
	// it is always drained an hour late.
	r.ev.drive(t, eventSent, 3, func() { clock.Advance(time.Second) })
	clock.Advance(time.Hour)
	rep := r.stop(t, exitOK)
	if rep.Latency.Echo.Max >= 3600000 {
		t.Fatalf("echo latency %+v holds the tool's own pause", rep.Latency.Echo)
	}
}

func TestRunCountsAConnectionThatStoppedEchoing(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := serve(t, func(c *net.TCPConn) {
		_, _ = io.CopyN(c, c, 16)
		_, _ = io.Copy(io.Discard, c)
		_ = c.Close()
	})
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "1", "-msg-size", "16", "-msg-interval", "1s", "-duration", "2h",
		"-connect-timeout", "5m")
	r.ev.wait(t, eventEstablished, 1)
	r.ev.wait(t, eventEcho, 1)
	r.ev.drive(t, eventSent, 3, func() { clock.Advance(time.Second) })
	clock.Advance(10 * time.Second) // past two intervals and the slack
	rep := r.stop(t, exitOK)
	if rep.Connections.SilentAtEnd != 1 || rep.Messages.Echoed != 1 || rep.Messages.Sent < 3 {
		t.Fatalf("silent %d, messages %+v", rep.Connections.SilentAtEnd, rep.Messages)
	}
}

// -connect-timeout covers connect, handshake and confirmation together.
func TestRunConfirmationGetsWhatTheDialLeft(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := serve(t, func(c *net.TCPConn) { _, _ = io.Copy(io.Discard, c) })
	r := startRun(t, func(e *env) {
		e.clock = clock
		dial := e.dial
		e.dial = func(ctx context.Context, source netip.Addr, address string) (tcpConn, error) {
			clock.Advance(5 * time.Minute) // the dial takes the whole limit
			return dial(ctx, source, address)
		}
	}, "-target", addr, "-connections", "1", "-connect-timeout", "5m", "-retry-delay", "1m")
	r.ev.wait(t, eventFailed, 1)
	rep := r.stop(t, exitFailed)
	wantCounts(t, rep.Connections.Errors, map[string]int64{"confirm-timeout": 1})
	if rep.Connections.FirstErrors["confirm-timeout"] != errNotConfirmed.Error() {
		t.Fatalf("texts %v", rep.Connections.FirstErrors)
	}
}
