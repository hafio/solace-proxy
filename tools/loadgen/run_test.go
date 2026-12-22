package main

import (
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestRunHoldsAHundredEchoConnectionsUntilInterrupted(t *testing.T) {
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, nil, "-target", addr, "-connections", "100", "-ramp", "0", "-msg-interval", "10ms", "-duration", "1h")
	r.ev.wait(t, eventEstablished, 100)
	r.ev.wait(t, eventEcho, 200)
	rep := r.stop(t, exitOK)

	c := rep.Connections
	if !rep.Interrupted || c.Attempts != 100 || c.Established != 100 || c.PeakOpen != 100 || c.OpenAtEnd != 100 {
		t.Fatalf("interrupted %t, connections %+v", rep.Interrupted, c)
	}
	wantCounts(t, c.Errors, nil)
	wantCounts(t, c.Unexpected, nil)
	if m := rep.Messages; m.Echoed < 200 || m.Sent < m.Echoed || m.PerSecond <= 0 {
		t.Fatalf("messages %+v", m)
	}
	if rep.Latency.Connect.Count != 100 || rep.Latency.Establish.Count != 100 || rep.Latency.Echo.Count < 200 {
		t.Fatalf("latency counts %+v", rep.Latency)
	}
	md, err := os.ReadFile(r.out + ".md")
	if err != nil || !strings.Contains(string(md), "| established | 100 |") {
		t.Fatalf("markdown %v: %s", err, md)
	}
	csv, err := os.ReadFile(r.out + ".csv")
	if err != nil || string(csv) != csvHeader {
		t.Fatalf("without -metrics the CSV is its header: %v %q", err, csv)
	}
	if !strings.Contains(r.stdout.String(), "established 100") {
		t.Fatalf("stdout %q", r.stdout)
	}
}

func TestRunEndsAtItsDuration(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	addr := backend(t, fakebroker.BackendSink, "a1")
	r := startRun(t, func(e *env) { e.clock = clock },
		"-target", addr, "-connections", "100", "-ramp", "0", "-expect", "none", "-settle", "1s",
		"-msg-interval", "0", "-duration", "1h")
	// Each advance fires the settle timers that are armed by then.
	r.ev.drive(t, eventEstablished, 100, func() { clock.Advance(time.Second) })
	clock.Advance(time.Hour)
	r.exit(t, exitOK)
	rep := r.report(t)
	if rep.Interrupted || rep.Connections.OpenAtEnd != 100 || rep.Latency.Echo.Count != 0 {
		t.Fatalf("interrupted %t, %+v", rep.Interrupted, rep.Connections)
	}
}

func TestRunSpreadsSeveralTargetsAndSourceAddresses(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]int{} // server and source address
	server := func(name string) string {
		return serve(t, func(c *net.TCPConn) {
			ip := c.RemoteAddr().(*net.TCPAddr).IP.String()
			mu.Lock()
			seen[name+" "+ip]++
			mu.Unlock()
			echoAll(c)
		})
	}
	one, two := server("one"), server("two")
	r := startRun(t, nil, "-target", one, "-target", two, "-source-addr", "127.0.0.1", "-source-addr", "127.0.0.2",
		"-connections", "100", "-ramp", "0")
	r.ev.wait(t, eventEstablished, 100)
	rep := r.stop(t, exitOK)

	mu.Lock()
	defer mu.Unlock()
	for _, k := range []string{"one 127.0.0.1", "one 127.0.0.2", "two 127.0.0.1", "two 127.0.0.2"} {
		if seen[k] != 25 {
			t.Errorf("%s: %d connections, want 25 (all: %v)", k, seen[k], seen)
		}
	}
	if len(rep.Settings.Targets) != 2 || len(rep.Settings.Sources) != 2 {
		t.Fatalf("settings %+v", rep.Settings)
	}
}

func TestRunMovesToAnotherTargetWhenOneRefuses(t *testing.T) {
	refusing := serve(t, reset)
	working := serve(t, echoAll)
	r := startRun(t, nil, "-target", refusing, "-target", working, "-connections", "2", "-ramp", "0",
		"-retry-delay", "1ms")
	r.ev.wait(t, eventEstablished, 2)
	rep := r.stop(t, exitOK)
	wantCounts(t, rep.Connections.Errors, map[string]int64{"proxy-refused": 1})
	wantCounts(t, rep.Connections.Unexpected, nil)
}

func TestRunCountsTheNodesThatAnnounce(t *testing.T) {
	a1 := backend(t, fakebroker.BackendAnnounce, "a1")
	a2 := backend(t, fakebroker.BackendAnnounce, "a2")
	r := startRun(t, nil, "-target", a1, "-target", a2, "-connections", "10", "-ramp", "0", "-expect", "announce")
	r.ev.wait(t, eventEstablished, 10)
	rep := r.stop(t, exitOK)
	if rep.Nodes["a1"].Connections != 5 || rep.Nodes["a2"].Connections != 5 || rep.Nodes["a1"].First.IsZero() {
		t.Fatalf("nodes %+v", rep.Nodes)
	}
}

func TestRunChurnsWithEachCloseMode(t *testing.T) {
	for _, mode := range []string{closeFIN, closeReset} {
		t.Run(mode, func(t *testing.T) {
			clock := testkit.NewFakeClock(time.Time{})
			addr, ended := endings(t)
			r := startRun(t, func(e *env) { e.clock = clock },
				"-target", addr, "-connections", "100", "-ramp", "0", "-msg-interval", "0",
				"-churn", "600", "-churn-close", mode, "-duration", "2h", "-connect-timeout", "5m")
			r.ev.wait(t, eventEstablished, 100)
			// 600 percent a minute of 100: one every 100 ms.
			for i := range 10 {
				clock.Advance(100 * time.Millisecond)
				r.ev.wait(t, eventChurned, int64(i+1))
			}
			// Ten are opened again: 110 attempts in all, 100 open.
			r.ev.wait(t, eventEstablished, 110)
			wantEndings(t, ended, 10, mode)
			rep := r.stop(t, exitOK)
			c := rep.Connections
			if c.Churned != 10 || c.Attempts != 110 || c.Established != 110 || c.OpenAtEnd != 100 {
				t.Fatalf("connections %+v", c)
			}
			wantCounts(t, c.Errors, nil)
			wantCounts(t, c.Unexpected, nil)
		})
	}
}

func TestRunStormsWithEachCloseModeAndRecovers(t *testing.T) {
	for _, tc := range []struct{ mode, spread string }{{closeReset, "0"}, {closeFIN, "10s"}} {
		t.Run(tc.mode, func(t *testing.T) {
			clock := testkit.NewFakeClock(time.Time{})
			addr, ended := endings(t)
			r := startRun(t, func(e *env) { e.clock = clock },
				"-target", addr, "-connections", "100", "-ramp", "0", "-msg-interval", "0",
				"-storm-at", "1h", "-storm-close", tc.mode, "-storm-spread", tc.spread,
				"-duration", "2h", "-connect-timeout", "5m")
			r.ev.wait(t, eventEstablished, 100)
			clock.Advance(time.Hour)
			r.ev.wait(t, eventStormed, 100)
			r.ev.drive(t, eventEstablished, 200, func() { clock.Advance(100 * time.Millisecond) })
			wantEndings(t, ended, 100, tc.mode)
			rep := r.stop(t, exitOK)
			s := rep.Storm
			if s.Closed != 100 || s.Recovered != 100 || s.Target != 100 || s.Started == nil || s.RecoveredSeconds == nil {
				t.Fatalf("storm %+v", s)
			}
			// The last of the spread slots waits 9.9 s.
			if tc.spread == "10s" && *s.RecoveredSeconds < 9.9 {
				t.Fatalf("recovered after %v s", *s.RecoveredSeconds)
			}
			if rep.Connections.Established != 200 || rep.Connections.OpenAtEnd != 100 {
				t.Fatalf("connections %+v", rep.Connections)
			}
			wantCounts(t, rep.Connections.Unexpected, nil)
		})
	}
}

// A consumer that stops reading is cut: the server floods it until its own
// write blocks, which says that the reader has stopped, then resets.
func TestRunStalledConsumerThatIsCut(t *testing.T) {
	flood := make(chan struct{})
	var once sync.Once
	addr := serve(t, func(c *net.TCPConn) {
		first := false
		once.Do(func() { first = true })
		if !first {
			echoAll(c)
			return
		}
		buf := make([]byte, 64)
		if _, err := c.Read(buf); err != nil {
			return
		}
		_, _ = c.Write(buf)
		<-flood
		big := make([]byte, 64<<10)
		for {
			_ = c.SetWriteDeadline(time.Now().Add(time.Second))
			if _, err := c.Write(big); err != nil {
				reset(c)
				return
			}
		}
	})
	release := sync.OnceFunc(func() { close(flood) })
	t.Cleanup(release) // before serve's cleanup, which waits for the handler
	r := startRun(t, nil, "-target", addr, "-connections", "1", "-msg-size", "64", "-msg-interval", "5ms",
		"-stall", "1", "-stall-after", "1ms", "-retry-delay", "1ms")
	r.ev.wait(t, eventStalled, 1)
	release()
	r.ev.wait(t, eventStallCut, 1)
	// The slot opens again and does not stall a second time.
	r.ev.wait(t, eventEstablished, 2)
	rep := r.stop(t, exitOK)
	if rep.Stall.Stalled != 1 || rep.Stall.Cut != 1 || rep.Stall.ToCut.Count != 1 {
		t.Fatalf("stall %+v", rep.Stall)
	}
	wantCounts(t, rep.Connections.Unexpected, nil) // a cut is not counted twice
}

// The far side ends a stalled connection while the writer is idle: the
// reader sees it, and it counts as a cut all the same.
func TestRunStalledConsumerCutSeenByTheReader(t *testing.T) {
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
	t.Cleanup(func() { close(cut) }) // the test only sends on it
	r := startRun(t, nil, "-target", addr, "-connections", "1", "-msg-interval", "1h", "-stall", "1",
		"-stall-after", "2s", "-retry-delay", "1m")
	r.ev.wait(t, eventStalled, 1)
	cut <- struct{}{}
	r.ev.wait(t, eventStallCut, 1)
	rep := r.stop(t, exitOK)
	if rep.Stall.Cut != 1 || rep.Connections.UnexpectedTotal != 0 {
		t.Fatalf("stall %+v, %+v", rep.Stall, rep.Connections)
	}
}

func TestRunClosesAStalledConnectionAtTheEnd(t *testing.T) {
	for _, mode := range []string{closeFIN, closeReset} {
		t.Run(mode, func(t *testing.T) {
			clock := testkit.NewFakeClock(time.Time{})
			addr, ended := endings(t)
			r := startRun(t, func(e *env) { e.clock = clock },
				"-target", addr, "-connections", "2", "-ramp", "0", "-msg-interval", "1s",
				"-stall", "1", "-stall-after", "1s", "-storm-at", "1h", "-storm-close", mode,
				"-duration", "2h", "-connect-timeout", "5m")
			r.ev.wait(t, eventEstablished, 2)
			clock.Advance(time.Second)
			r.ev.wait(t, eventStalled, 1)
			clock.Advance(time.Hour)
			r.ev.wait(t, eventStormed, 2) // the storm closes stalled ones too
			r.ev.wait(t, eventEstablished, 4)
			wantEndings(t, ended, 2, mode)
			rep := r.stop(t, exitOK)
			if rep.Stall.Stalled != 1 || rep.Stall.Cut != 0 {
				t.Fatalf("stall %+v", rep.Stall)
			}
		})
	}
}

func TestRunClassifiesConnectionsThatNeverGotThrough(t *testing.T) {
	// readFirst reads the client's first message, so that a close after it
	// is a clean end and not a reset.
	readFirst := func(then func(c *net.TCPConn)) func(*net.TCPConn) {
		return func(c *net.TCPConn) {
			buf := make([]byte, 16)
			total := 0
			for total < len(buf) {
				n, err := c.Read(buf[total:])
				if err != nil {
					return
				}
				total += n
			}
			then(c)
		}
	}
	closeClean := func(c *net.TCPConn) { _ = c.Close() }
	greet := func(text string, then func(c *net.TCPConn)) func(*net.TCPConn) {
		return func(c *net.TCPConn) {
			_, _ = c.Write([]byte(text))
			then(c)
		}
	}
	hold := func(c *net.TCPConn) {
		buf := make([]byte, 64)
		for {
			if _, err := c.Read(buf); err != nil {
				return
			}
		}
	}
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	nobody := closed.Addr().String()
	_ = closed.Close()

	for _, tc := range []struct {
		kind, addr, expect string
	}{
		{"proxy-refused", serve(t, reset), expectEcho},
		{"closed-early", serve(t, readFirst(closeClean)), expectEcho},
		{"confirm-timeout", serve(t, hold), expectEcho},
		{"refused", nobody, expectEcho},
		{"announce-invalid", serve(t, greet("Not A Name\n", hold)), expectAnnounce},
		{"announce-invalid", serve(t, greet(strings.Repeat("a", maxAnnounce), hold)), expectAnnounce},
		{"closed-early", serve(t, greet("a1", func(c *net.TCPConn) { _ = c.CloseWrite(); hold(c) })), expectAnnounce},
	} {
		t.Run(tc.kind+" "+tc.expect, func(t *testing.T) {
			args := []string{"-target", tc.addr, "-connections", "1", "-msg-size", "16", "-msg-interval", "0",
				"-expect", tc.expect, "-retry-delay", "1m"}
			if tc.kind == "confirm-timeout" {
				args = append(args, "-connect-timeout", "1s")
			}
			r := startRun(t, nil, args...)
			r.ev.wait(t, eventFailed, 1)
			rep := r.stop(t, exitFailed) // nothing was ever established
			wantCounts(t, rep.Connections.Errors, map[string]int64{tc.kind: 1})
			wantCounts(t, rep.Connections.Unexpected, nil)
			if !strings.Contains(r.stderr.String(), "no connection was ever established") {
				t.Fatalf("stderr %q", r.stderr)
			}
		})
	}
}

func TestRunCountsUnexpectedCloses(t *testing.T) {
	for _, tc := range []struct {
		kind  string
		close func(*net.TCPConn)
		flag  bool
		exit  int
	}{
		{"lost-reset", reset, false, exitOK},
		{"lost-eof", func(c *net.TCPConn) { _ = c.CloseWrite() }, true, exitUnexpected},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			kill := make(chan struct{})
			addr := serve(t, func(c *net.TCPConn) {
				buf := make([]byte, 16)
				if _, err := c.Read(buf); err != nil {
					return
				}
				_, _ = c.Write(buf)
				<-kill
				tc.close(c)
			})
			t.Cleanup(func() { close(kill) })
			args := []string{"-target", addr, "-connections", "1", "-msg-size", "16", "-msg-interval", "0",
				"-retry-delay", "1m"}
			if tc.flag {
				args = append(args, "-fail-on-unexpected-close")
			}
			r := startRun(t, nil, args...)
			r.ev.wait(t, eventEstablished, 1)
			kill <- struct{}{}
			r.ev.wait(t, eventLost, 1)
			rep := r.stop(t, tc.exit)
			c := rep.Connections
			wantCounts(t, c.Unexpected, map[string]int64{tc.kind: 1})
			if c.UnexpectedTotal != 1 || c.FirstUnexpected == nil || c.LastUnexpected == nil || c.OpenAtEnd != 0 {
				t.Fatalf("connections %+v", c)
			}
		})
	}
}

// writeFails is a connection whose second write fails: the writer reports it
// while the reader still waits.
type writeFails struct {
	tcpConn
	mu     sync.Mutex
	writes int
}

func (w *writeFails) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writes++
	if w.writes > 1 {
		return 0, os.ErrClosed
	}
	return w.tcpConn.Write(b)
}

func TestRunEndsAConnectionWhoseWriteFails(t *testing.T) {
	addr := serve(t, echoAll)
	r := startRun(t, func(e *env) {
		e.closeWait = 500 * time.Millisecond
		e.dial = wrapDial(e.dial, func(c tcpConn) tcpConn { return &writeFails{tcpConn: c} })
	}, "-target", addr, "-connections", "1", "-msg-interval", "500ms", "-retry-delay", "1m")
	r.ev.wait(t, eventLost, 1)
	rep := r.stop(t, exitOK)
	// The reader waited out its deadline, and its error names the end.
	wantCounts(t, rep.Connections.Unexpected, map[string]int64{"lost-timeout": 1})
}

func TestRunStopsDuringTheRamp(t *testing.T) {
	addr := backend(t, fakebroker.BackendEcho, "a1")
	r := startRun(t, nil, "-target", addr, "-connections", "100", "-ramp", "1", "-duration", "1h")
	r.ev.wait(t, eventEstablished, 1)
	rep := r.stop(t, exitOK)
	if got := rep.Connections.Attempts; got >= 100 {
		t.Fatalf("attempts %s: the ramp was not cut", strconv.FormatInt(got, 10))
	}
}
