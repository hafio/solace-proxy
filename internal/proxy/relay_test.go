package proxy

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

// sides returns the end that acts first and the other end.
func (g *rig) sides(clientFirst bool) (first, other *net.TCPConn) {
	if clientFirst {
		return g.client, g.upstream
	}
	return g.upstream, g.client
}

// ends returns the two outer ends by name.
func (g *rig) ends() map[string]*net.TCPConn {
	return map[string]*net.TCPConn{"client": g.client, "upstream": g.upstream}
}

// finish ends a connection cleanly: first sends its end of stream, and
// other closes once it has read it, so the order of the two ends is fixed.
func finish(t *testing.T, first, other *net.TCPConn) {
	t.Helper()
	closeWrite(t, first)
	if err := testkit.ExpectClosed(t, other, testkit.Wait); err != io.EOF {
		t.Fatalf("read ended with %v, want io.EOF", err)
	}
	if err := other.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// whoFirst is the case list of every close test: the client acts first, or
// the upstream does.
type whoFirst struct {
	name        string
	clientFirst bool
}

func bothWays() []whoFirst {
	return []whoFirst{{"client first", true}, {"upstream first", false}}
}

func TestRelayCleanCloseBecomesHalfCloseOnTheOtherLeg(t *testing.T) {
	for _, tc := range bothWays() {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			clock := newNotifyClock()
			res := startRelay(newTestRelayer(t, clock, nil), g, nil, time.Time{})
			first, other := g.sides(tc.clientFirst)

			write(t, first, "ping")
			closeWrite(t, first)
			if got := read(t, other, 4); got != "ping" {
				t.Fatalf("other leg read %q, want ping", got)
			}
			// The other leg sees the end of the stream, not a reset ...
			if err := testkit.ExpectClosed(t, other, testkit.Wait); err != io.EOF {
				t.Fatalf("other leg read ended with %v, want io.EOF", err)
			}
			if d := awaitArmed(t, clock); d != halfClose {
				t.Errorf("half-close timer armed for %v, want %v", d, halfClose)
			}
			// ... and its own direction still flows through the relay: a half
			// close.
			write(t, other, "pong")
			if got := read(t, first, 4); got != "pong" {
				t.Fatalf("first leg read %q, want pong", got)
			}

			if err := other.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			if err := testkit.ExpectClosed(t, first, testkit.Wait); err != io.EOF {
				t.Errorf("first leg read ended with %v, want io.EOF", err)
			}
			r := result(t, res)
			want := RelayResult{ToUpstream: 4, ToClient: 4, Reason: CloseUpstream}
			if tc.clientFirst {
				want.Reason = CloseClient
			}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
			if n := clock.Pending(); n != 0 {
				t.Errorf("%d timers still armed after the relay, want 0", n)
			}
		})
	}
}

func TestRelayResetBecomesAbortiveCloseOnTheOtherLeg(t *testing.T) {
	for _, tc := range bothWays() {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, nil, time.Time{})
			first, other := g.sides(tc.clientFirst)

			write(t, first, "ping")
			if got := read(t, other, 4); got != "ping" {
				t.Fatalf("other leg read %q, want ping", got)
			}
			abort(t, first)
			if err := testkit.ExpectClosed(t, other, testkit.Wait); !IsReset(err) {
				t.Errorf("other leg read ended with %v, want a reset", err)
			}
			r := result(t, res)
			if r.Reason != CloseReset || !IsReset(r.Err) {
				t.Errorf("reason = %s, err = %v, want reset with a reset error", r.Reason, r.Err)
			}
			wantUp, wantDown := int64(4), int64(0)
			if !tc.clientFirst {
				wantUp, wantDown = 0, 4
			}
			if r.ToUpstream != wantUp || r.ToClient != wantDown {
				t.Errorf("bytes = %d to the upstream, %d to the client, want %d and %d",
					r.ToUpstream, r.ToClient, wantUp, wantDown)
			}
		})
	}
}

func TestRelayHalfCloseTimeoutEndsAConnectionWhoseSecondDirectionNeverEnds(t *testing.T) {
	for _, tc := range bothWays() {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			clock := newNotifyClock()
			res := startRelay(newTestRelayer(t, clock, nil), g, nil, time.Time{})
			first, other := g.sides(tc.clientFirst)

			closeWrite(t, first)
			if err := testkit.ExpectClosed(t, other, testkit.Wait); err != io.EOF {
				t.Fatalf("other leg read ended with %v, want io.EOF", err)
			}
			if d := awaitArmed(t, clock); d != halfClose {
				t.Fatalf("half-close timer armed for %v, want %v", d, halfClose)
			}
			// One nanosecond before the timeout the open direction still flows.
			clock.Advance(halfClose - time.Nanosecond)
			write(t, other, "late")
			if got := read(t, first, 4); got != "late" {
				t.Fatalf("first leg read %q, want late", got)
			}

			clock.Advance(time.Nanosecond)
			r := result(t, res)
			want := RelayResult{ToUpstream: 4, Reason: CloseHalfCloseTimeout}
			if tc.clientFirst {
				want = RelayResult{ToClient: 4, Reason: CloseHalfCloseTimeout}
			}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
			// The timeout closes both legs abortively. The leg that waits for
			// data reads the reset; the other leg has read the end of the stream
			// before, and a socket in that state reports end of stream for ever.
			if err := testkit.ExpectClosed(t, first, testkit.Wait); !IsReset(err) {
				t.Errorf("first leg read ended with %v, want a reset", err)
			}
			for name, c := range map[string]*net.TCPConn{"client leg": g.pc, "upstream leg": g.pu} {
				if _, err := c.Write([]byte("x")); !errors.Is(err, net.ErrClosed) {
					t.Errorf("write on the proxy's %s = %v, want it closed", name, err)
				}
			}
		})
	}
}

func TestRelayPrefaceArrivesFirstAndIntact(t *testing.T) {
	g := newRig(t)
	// 66 KiB is the most that is ever replayed (design 6.3).
	preface := pattern(66 << 10)
	// The client's own bytes wait in the proxy's socket when the relay starts;
	// they must still come after the preface.
	write(t, g.client, "after")
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, preface, time.Now().Add(testkit.Wait))

	got := testkit.ReadFull(t, g.upstream, len(preface)+5, testkit.Wait)
	if !bytes.Equal(got[:len(preface)], preface) {
		t.Errorf("the upstream did not read the preface first and intact")
	}
	if tail := string(got[len(preface):]); tail != "after" {
		t.Errorf("after the preface the upstream read %q, want after", tail)
	}
	finish(t, g.client, g.upstream)
	r := result(t, res)
	want := RelayResult{ToUpstream: 5, Preface: len(preface), Reason: CloseClient}
	if r != want {
		t.Errorf("result = %+v, want %+v", r, want)
	}
}

func TestRelayPrefaceFailsWithinItsDeadlineWhenTheUpstreamNeverReads(t *testing.T) {
	g := newRig(t)
	// The write must block, on every operating system. A preface larger than
	// the buffers is not enough: Windows takes a single large overlapped send
	// without a reader on the other end (and ignores the small buffer sizes),
	// so the write would return and the relay would go on to copy for ever.
	// So the test fills the socket until a write times out, as the standard
	// library's own timeout tests do, and the preface meets a full socket.
	if err := g.pu.SetWriteBuffer(4096); err != nil {
		t.Fatalf("set write buffer: %v", err)
	}
	if err := g.upstream.SetReadBuffer(4096); err != nil {
		t.Fatalf("set read buffer: %v", err)
	}
	fillUntilBlocked(t, g.pu)
	preface := make([]byte, 1<<20)
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, preface, time.Now().Add(200*time.Millisecond))

	// result fails the test when the relay outlives the deadline by seconds.
	r := result(t, res)
	if r.Reason != ClosePrefaceFailed {
		t.Errorf("reason = %s, want %s", r.Reason, ClosePrefaceFailed)
	}
	if !errors.Is(r.Err, os.ErrDeadlineExceeded) || !strings.Contains(r.Err.Error(), "raise limits.handshake_timeout") {
		t.Errorf("err = %v, want a deadline error with the hint to raise the handshake timeout", r.Err)
	}
	if r.Preface >= len(preface) || r.ToUpstream != 0 || r.ToClient != 0 {
		t.Errorf("result = %+v, want a partial preface and no relayed bytes", r)
	}
	// A failed handshake resets the client (design 6.1).
	if err := testkit.ExpectClosed(t, g.client, testkit.Wait); !IsReset(err) {
		t.Errorf("client read ended with %v, want a reset", err)
	}
}

func TestRelayPrefaceFailsWhenTheUpstreamIsGone(t *testing.T) {
	g := newRig(t)
	abort(t, g.upstream)
	// The proxy's socket has seen the reset before the relay writes to it.
	if err := testkit.ExpectClosed(t, g.pu, testkit.Wait); !IsReset(err) {
		t.Fatalf("proxy read ended with %v, want a reset", err)
	}
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, []byte("hello"), time.Now().Add(testkit.Wait))
	r := result(t, res)
	if r.Reason != ClosePrefaceFailed || r.Err == nil || errors.Is(r.Err, os.ErrDeadlineExceeded) {
		t.Errorf("reason = %s, err = %v, want %s with a write error", r.Reason, r.Err, ClosePrefaceFailed)
	}
	// The hint names what happened, not the handshake timeout.
	if msg := r.Err.Error(); !strings.Contains(msg, "closed or reset the connection during the preface") ||
		strings.Contains(msg, "handshake_timeout") {
		t.Errorf("err = %v, want the hint that the node closed or reset the connection", r.Err)
	}
	if err := testkit.ExpectClosed(t, g.client, testkit.Wait); !IsReset(err) {
		t.Errorf("client read ended with %v, want a reset", err)
	}
}

func TestRelayRefusesAPrefaceWithoutADeadline(t *testing.T) {
	g := newRig(t)
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, []byte("hello"), time.Time{})
	r := result(t, res)
	if r.Reason != ClosePrefaceFailed || r.Err == nil || !strings.Contains(r.Err.Error(), "no write deadline") {
		t.Errorf("reason = %s, err = %v, want %s for the missing deadline", r.Reason, r.Err, ClosePrefaceFailed)
	}
	if r.Preface != 0 {
		t.Errorf("preface bytes = %d, want 0", r.Preface)
	}
	for name, c := range g.ends() {
		if err := testkit.ExpectClosed(t, c, testkit.Wait); !IsReset(err) {
			t.Errorf("%s read ended with %v, want a reset", name, err)
		}
	}
}

func TestRelayClearsEveryDeadlineBeforeTheCopy(t *testing.T) {
	for _, tc := range []struct {
		name    string
		preface string
	}{{"with a preface", "hello"}, {"without a preface", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			// Deadlines that have passed, as a handshake leaves them behind: a
			// copy that still ran under one would fail at once.
			past := time.Unix(1, 0)
			for _, c := range []*net.TCPConn{g.pc, g.pu} {
				if err := c.SetDeadline(past); err != nil {
					t.Fatalf("set deadline: %v", err)
				}
			}
			res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, []byte(tc.preface), time.Now().Add(testkit.Wait))

			write(t, g.client, "ping")
			if got, want := read(t, g.upstream, len(tc.preface)+4), tc.preface+"ping"; got != want {
				t.Fatalf("upstream read %q, want %q", got, want)
			}
			write(t, g.upstream, "pong")
			if got := read(t, g.client, 4); got != "pong" {
				t.Fatalf("client read %q, want pong", got)
			}
			finish(t, g.client, g.upstream)
			r := result(t, res)
			want := RelayResult{ToUpstream: 4, ToClient: 4, Preface: len(tc.preface), Reason: CloseClient}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
		})
	}
}

// send writes n pattern bytes to c and then half-closes it.
func send(c *net.TCPConn, n int) <-chan error {
	out := make(chan error, 1)
	go func() {
		if err := c.SetWriteDeadline(time.Now().Add(2 * testkit.Wait)); err != nil {
			out <- err
			return
		}
		if _, err := c.Write(pattern(n)); err != nil {
			out <- err
			return
		}
		out <- c.CloseWrite()
	}()
	return out
}

type received struct {
	data []byte
	err  error
}

// receive reads c to the end of the stream.
func receive(c *net.TCPConn) <-chan received {
	out := make(chan received, 1)
	go func() {
		if err := c.SetReadDeadline(time.Now().Add(2 * testkit.Wait)); err != nil {
			out <- received{err: err}
			return
		}
		b, err := io.ReadAll(c)
		out <- received{data: b, err: err}
	}()
	return out
}

func TestRelayByteCountsAreExact(t *testing.T) {
	const up, down = 3<<20 + 17, 1<<20 + 5
	g := newRig(t)
	preface := pattern(100)
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, preface, time.Now().Add(testkit.Wait))

	atUpstream, atClient := receive(g.upstream), receive(g.client)
	sentUp, sentDown := send(g.client, up), send(g.upstream, down)
	for name, ch := range map[string]<-chan error{"client": sentUp, "upstream": sentDown} {
		if err := <-ch; err != nil {
			t.Fatalf("%s send: %v", name, err)
		}
	}
	gotUp, gotDown := <-atUpstream, <-atClient
	if gotUp.err != nil || gotDown.err != nil {
		t.Fatalf("receive: upstream %v, client %v", gotUp.err, gotDown.err)
	}
	if !bytes.Equal(gotUp.data, append(pattern(100), pattern(up)...)) {
		t.Errorf("the upstream read %d bytes that are not the preface and the client's %d bytes", len(gotUp.data), up)
	}
	if !bytes.Equal(gotDown.data, pattern(down)) {
		t.Errorf("the client read %d bytes that are not the upstream's %d bytes", len(gotDown.data), down)
	}
	r := result(t, res)
	if r.ToUpstream != up || r.ToClient != down || r.Preface != len(preface) || r.Err != nil {
		t.Errorf("result = %+v, want %d bytes to the upstream, %d to the client and a %d-byte preface",
			r, up, down, len(preface))
	}
	if r.Reason != CloseClient && r.Reason != CloseUpstream {
		t.Errorf("reason = %s, want a clean close", r.Reason)
	}
}

func TestRelayCopyStepCanBeSwapped(t *testing.T) {
	g := newRig(t)
	var calls atomic.Int32
	cp := func(dst, src *net.TCPConn) (int64, error) {
		calls.Add(1)
		return io.Copy(dst, src)
	}
	res := startRelay(newTestRelayer(t, newNotifyClock(), cp), g, nil, time.Time{})
	write(t, g.client, "ping")
	if got := read(t, g.upstream, 4); got != "ping" {
		t.Fatalf("upstream read %q, want ping", got)
	}
	finish(t, g.upstream, g.client)
	r := result(t, res)
	want := RelayResult{ToUpstream: 4, Reason: CloseUpstream}
	if r != want {
		t.Errorf("result = %+v, want %+v", r, want)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("the swapped copy step ran %d times, want once per direction", n)
	}
}

func TestRelayCopyErrorClosesBothLegsAbortively(t *testing.T) {
	g := newRig(t)
	boom := errors.New("boom")
	cp := func(dst, src *net.TCPConn) (int64, error) {
		if dst == g.pu {
			return 7, boom
		}
		return io.Copy(dst, src)
	}
	res := startRelay(newTestRelayer(t, newNotifyClock(), cp), g, nil, time.Time{})
	r := result(t, res)
	if r.Reason != CloseError || !errors.Is(r.Err, boom) || r.ToUpstream != 7 {
		t.Errorf("result = %+v, want %s wrapping the copy error after 7 bytes", r, CloseError)
	}
	for name, c := range g.ends() {
		if err := testkit.ExpectClosed(t, c, testkit.Wait); !IsReset(err) {
			t.Errorf("%s read ended with %v, want a reset", name, err)
		}
	}
}

func TestRelayEndsGracefullyWhenTheProxyClosesALeg(t *testing.T) {
	for _, tc := range []struct {
		name   string
		closed func(g *rig) []*net.TCPConn
	}{
		{"client leg", func(g *rig) []*net.TCPConn { return []*net.TCPConn{g.pc} }},
		{"upstream leg", func(g *rig) []*net.TCPConn { return []*net.TCPConn{g.pu} }},
		{"both legs", func(g *rig) []*net.TCPConn { return []*net.TCPConn{g.pc, g.pu} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, nil, time.Time{})
			// Both directions are copying.
			write(t, g.client, "a")
			if got := read(t, g.upstream, 1); got != "a" {
				t.Fatalf("upstream read %q, want a", got)
			}
			write(t, g.upstream, "b")
			if got := read(t, g.client, 1); got != "b" {
				t.Fatalf("client read %q, want b", got)
			}
			// What the close function of the registry does at shutdown.
			for _, c := range tc.closed(g) {
				// The error says that the relay closed the socket first.
				_ = c.Close()
			}
			// Both legs get a FIN, not a reset (design 8 step 5).
			for name, c := range g.ends() {
				if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
					t.Errorf("%s read ended with %v, want io.EOF", name, err)
				}
			}
			r := result(t, res)
			want := RelayResult{ToUpstream: 1, ToClient: 1, Reason: CloseProxy}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
		})
	}
}

func TestRelayOnALegTheProxyClosedBeforeTheCopy(t *testing.T) {
	for _, tc := range []struct {
		name    string
		preface string
		closed  func(g *rig) *net.TCPConn
		open    func(g *rig) *net.TCPConn
	}{
		{
			"client leg, no preface", "",
			func(g *rig) *net.TCPConn { return g.pc },
			func(g *rig) *net.TCPConn { return g.upstream },
		},
		{
			"upstream leg, preface", "hello",
			func(g *rig) *net.TCPConn { return g.pu },
			func(g *rig) *net.TCPConn { return g.client },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			if err := tc.closed(g).Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, []byte(tc.preface), time.Now().Add(testkit.Wait))
			r := result(t, res)
			want := RelayResult{Reason: CloseProxy}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
			// The leg that was still open is closed gracefully.
			if err := testkit.ExpectClosed(t, tc.open(g), testkit.Wait); err != io.EOF {
				t.Errorf("open leg read ended with %v, want io.EOF", err)
			}
		})
	}
}

// A leg that was closed from outside by the time the relay passes a half
// close on is the proxy's own close, not a failure. (A half close that fails
// on a leg the peer reset is TestRelayHalfCloseOnAResetLegIsAReset.)
func TestRelayHalfCloseOnALegClosedFromOutsideIsProxyClosed(t *testing.T) {
	g := newRig(t)
	release := make(chan struct{})
	cp := func(dst, _ *net.TCPConn) (int64, error) {
		if dst == g.pu {
			// A clean end, and the leg is closed when the relay calls
			// CloseWrite on it.
			return 0, dst.Close()
		}
		<-release
		return 0, nil
	}
	res := startRelay(newTestRelayer(t, newNotifyClock(), cp), g, nil, time.Time{})
	// Both legs are closed before the other direction ends.
	if err := testkit.ExpectClosed(t, g.client, testkit.Wait); err != io.EOF {
		t.Errorf("client read ended with %v, want io.EOF", err)
	}
	close(release)
	r := result(t, res)
	want := RelayResult{Reason: CloseProxy}
	if r != want {
		t.Errorf("result = %+v, want %+v", r, want)
	}
}

func TestNewRelayerChecksItsOptions(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	for _, tc := range []struct {
		name string
		opts RelayOptions
		want string
	}{
		{"no clock", RelayOptions{HalfCloseTimeout: halfClose}, "no clock"},
		{"zero timeout", RelayOptions{Clock: clock}, "half-close timeout 0s"},
		{"negative timeout", RelayOptions{Clock: clock, HalfCloseTimeout: -time.Second}, "half-close timeout -1s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewRelayer(tc.opts)
			if r != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("NewRelayer = %v, %v, want an error naming %q", r, err, tc.want)
			}
		})
	}
}

// The relay takes and passes only *net.TCPConn: no wrapper type can reach
// the copy step and lose splice (F-G1, F-G5).
func TestRelayTakesAndPassesOnlyTCPConn(t *testing.T) {
	raw := reflect.TypeOf((*net.TCPConn)(nil))
	relay := reflect.TypeOf((*Relayer).Relay)
	for _, i := range []int{1, 2} {
		if got := relay.In(i); got != raw {
			t.Errorf("Relay parameter %d is %v, want %v", i, got, raw)
		}
	}
	cp := reflect.TypeOf(CopyFunc(nil))
	for i := 0; i < cp.NumIn(); i++ {
		if got := cp.In(i); got != raw {
			t.Errorf("CopyFunc parameter %d is %v, want %v", i, got, raw)
		}
	}
}

func TestCloseReasonsAreDistinctWords(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range AllCloseReasons() {
		s := r.String()
		if s == "" || seen[s] || strings.ContainsAny(s, " _") || strings.ToLower(s) != s {
			t.Errorf("close reason %q is empty, repeated or not a lower-case word with dashes", s)
		}
		seen[s] = true
	}
	if len(seen) != 7 {
		t.Errorf("%d close reasons, want 7", len(seen))
	}
}

// streamBlock is one period of the endless byte stream of the stop tests:
// position k of the stream holds block[k % len(block)].
func streamBlock() []byte { return pattern(1 << 16) }

func TestStopOnAnIdleRelayGivesBothPeersAFIN(t *testing.T) {
	for _, tc := range []struct {
		name string
		stop func(g *rig) *Stopper
	}{
		{"both legs attached", attached},
		// The relay stops the reads of both its legs itself.
		{"upstream never attached", func(g *rig) *Stopper { return NewStopper(g.pc) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			stop := tc.stop(g)
			res := startStoppable(newTestRelayer(t, newNotifyClock(), nil), g, nil, time.Time{}, stop)
			// Both directions are copying.
			write(t, g.client, "a")
			if got := read(t, g.upstream, 1); got != "a" {
				t.Fatalf("upstream read %q, want a", got)
			}
			write(t, g.upstream, "b")
			if got := read(t, g.client, 1); got != "b" {
				t.Fatalf("client read %q, want b", got)
			}
			stop.Stop()
			stop.Stop()
			if !stop.Stopped() {
				t.Errorf("Stopped = false after Stop")
			}
			for name, c := range g.ends() {
				if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
					t.Errorf("%s read ended with %v, want io.EOF", name, err)
				}
			}
			r := result(t, res)
			want := RelayResult{ToUpstream: 1, ToClient: 1, Reason: CloseProxy}
			if r != want {
				t.Errorf("result = %+v, want %+v", r, want)
			}
		})
	}
}

func TestStopWhileAPeerSendsLosesNoByteTheProxyRead(t *testing.T) {
	g := newRig(t)
	stop := attached(g)
	res := startStoppable(newTestRelayer(t, newNotifyClock(), nil), g, nil, time.Time{}, stop)
	block := streamBlock()

	// The client sends without a pause until its connection fails.
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		if err := g.client.SetWriteDeadline(time.Now().Add(2 * testkit.Wait)); err != nil {
			return
		}
		for {
			if _, err := g.client.Write(block); err != nil {
				return
			}
		}
	}()
	// The upstream reads to the end of the stream and checks every byte.
	type tally struct {
		n   int64
		bad int64
		err error
	}
	flowing, got := make(chan struct{}), make(chan tally, 1)
	go func() {
		var tl tally
		buf := make([]byte, 64<<10)
		if err := g.upstream.SetReadDeadline(time.Now().Add(2 * testkit.Wait)); err != nil {
			got <- tally{err: err}
			return
		}
		for {
			n, err := g.upstream.Read(buf)
			for i := 0; i < n; i++ {
				if buf[i] != block[(tl.n+int64(i))%int64(len(block))] {
					tl.bad++
				}
			}
			if tl.n < 1<<20 && tl.n+int64(n) >= 1<<20 {
				close(flowing)
			}
			tl.n += int64(n)
			if err != nil {
				if err != io.EOF {
					tl.err = err
				}
				got <- tl
				return
			}
		}
	}()
	select {
	case <-flowing:
	case <-time.After(testkit.Wait):
		t.Fatalf("no megabyte passed through the relay within %v", testkit.Wait)
	}
	stop.Stop()

	r := result(t, res)
	tl := <-got
	if r.Reason != CloseProxy || r.Err != nil {
		t.Errorf("result = %+v, want %s", r, CloseProxy)
	}
	// The receiver saw the end of the stream, not a reset, and holds every
	// byte the proxy read from the sender, in order.
	if tl.err != nil || tl.bad != 0 || tl.n != r.ToUpstream {
		t.Errorf("the upstream read %d bytes (%d wrong, err %v), the relay copied %d", tl.n, tl.bad, tl.err, r.ToUpstream)
	}
	<-sent
}

func TestStopWhileHalfClosed(t *testing.T) {
	g := newRig(t)
	clock := newNotifyClock()
	stop := attached(g)
	res := startStoppable(newTestRelayer(t, clock, nil), g, nil, time.Time{}, stop)
	closeWrite(t, g.client)
	if err := testkit.ExpectClosed(t, g.upstream, testkit.Wait); err != io.EOF {
		t.Fatalf("upstream read ended with %v, want io.EOF", err)
	}
	awaitArmed(t, clock)
	stop.Stop()
	r := result(t, res)
	want := RelayResult{Reason: CloseProxy}
	if r != want {
		t.Errorf("result = %+v, want %+v", r, want)
	}
	if err := testkit.ExpectClosed(t, g.client, testkit.Wait); err != io.EOF {
		t.Errorf("client read ended with %v, want io.EOF", err)
	}
	if n := clock.Pending(); n != 0 {
		t.Errorf("%d timers still armed after the relay, want 0", n)
	}
}

func TestStopBeforeTheRelayStartsRunsNoCopy(t *testing.T) {
	g := newRig(t)
	var calls atomic.Int32
	cp := func(dst, src *net.TCPConn) (int64, error) {
		calls.Add(1)
		return io.Copy(dst, src)
	}
	stop := attached(g)
	stop.Stop()
	res := startStoppable(newTestRelayer(t, newNotifyClock(), cp), g, []byte("hello"), time.Now().Add(testkit.Wait), stop)
	r := result(t, res)
	want := RelayResult{Preface: 5, Reason: CloseProxy}
	if r != want {
		t.Errorf("result = %+v, want %+v", r, want)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("the copy step ran %d times, want 0", n)
	}
	// The upstream got the preface and then a FIN; the client a FIN.
	if got := read(t, g.upstream, 5); got != "hello" {
		t.Errorf("upstream read %q, want hello", got)
	}
	for name, c := range g.ends() {
		if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
			t.Errorf("%s read ended with %v, want io.EOF", name, err)
		}
	}
}

func TestStopBeforeSetUpstreamReachesTheUpstreamLeg(t *testing.T) {
	g := newRig(t)
	stop := NewStopper(g.pc)
	if stop.Stopped() {
		t.Fatalf("Stopped = true before Stop")
	}
	stop.Stop()
	// The upstream leg is attached after the stop, and is stopped at once.
	stop.SetUpstream(g.pu)
	write(t, g.client, "a")
	write(t, g.upstream, "b")
	for name, c := range map[string]*net.TCPConn{"client leg": g.pc, "upstream leg": g.pu} {
		if _, err := c.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("read on the proxy's %s = %v, want the stop's deadline error", name, err)
		}
	}
}

func TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(t *testing.T) {
	g := newRig(t)
	stop := NewStopper(g.pc)
	guard := stopGuard{TCPConn: g.pc, stop: stop}
	blocked := func(when string) {
		t.Helper()
		if _, err := g.pc.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("read %s = %v, want the deadline error", when, err)
		}
	}

	// Before a stop the guard sets the deadline of the connection: a past
	// one fails the read, a later one replaces it.
	if err := guard.SetReadDeadline(time.Unix(1, 0)); err != nil {
		t.Fatalf("set a past read deadline: %v", err)
	}
	blocked("under a past deadline")
	if err := guard.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set a later read deadline: %v", err)
	}
	write(t, g.client, "a")
	if n, err := g.pc.Read(make([]byte, 1)); n != 1 || err != nil {
		t.Fatalf("read under the later deadline = %d, %v; want the byte", n, err)
	}

	// The deadline is set first and the stop comes after it: the stop wins.
	stop.Stop()
	write(t, g.client, "b")
	blocked("after the stop")
	// The stop came first and the deadline calls of the peek come after it,
	// the one that sets and the one that clears: both leave the stop in place
	// and report no error.
	if err := guard.SetReadDeadline(time.Now().Add(testkit.Wait)); err != nil {
		t.Fatalf("set a read deadline after the stop: %v", err)
	}
	blocked("after a deadline was set over the stop")
	if err := guard.SetReadDeadline(time.Time{}); err != nil {
		t.Fatalf("clear the read deadline after the stop: %v", err)
	}
	blocked("after the deadline was cleared over the stop")

	// A connection that is closed reports its error through the guard.
	closed := NewStopper(g.pu)
	if err := g.pu.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := closed.SetReadDeadline(time.Now().Add(testkit.Wait)); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("SetReadDeadline on a closed connection = %v, want net.ErrClosed", err)
	}
}

func TestStopBeforeThePeekSetsItsDeadlineEndsThePeek(t *testing.T) {
	g := newRig(t)
	stop := NewStopper(g.pc)
	// The client is mid-hello and the stop comes before the peek has set its
	// read deadline: the order that the accept path cannot force.
	write(t, g.client, string(hello(t, hostSNI)[:10]))
	stop.Stop()
	out := make(chan PeekResult, 1)
	go func() {
		out <- Peek(stopGuard{TCPConn: g.pc, stop: stop}, time.Now().Add(time.Minute))
	}()
	select {
	case res := <-out:
		if res.Kind != HelloTimeout {
			t.Errorf("peek of a stopped connection = kind %d, want the timeout class", res.Kind)
		}
	case <-time.After(testkit.Wait):
		t.Fatalf("the peek of a stopped connection did not end within %v; its own deadline is a minute away", testkit.Wait)
	}
	// Neither the deadline of the peek nor its clearing call replaced the
	// one of the stop.
	if _, err := g.pc.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("read after the peek = %v, want the stop's deadline error", err)
	}
}

func TestStopperRunsTheRegisteredFunctionOnce(t *testing.T) {
	g := newRig(t)
	ran := 0
	count := func() { ran++ }

	// A function that was cleared again does not run.
	cleared := NewStopper(g.pc)
	cleared.OnStop(count)
	cleared.OnStop(nil)
	cleared.Stop()
	if ran != 0 {
		t.Fatalf("a cleared function ran %d times, want 0", ran)
	}

	stop := NewStopper(g.pc)
	stop.OnStop(count)
	stop.Stop()
	stop.Stop()
	if ran != 1 {
		t.Fatalf("the registered function ran %d times after two stops, want 1", ran)
	}
	// Registered after the stop, a function runs at once and is not kept.
	stop.OnStop(count)
	if ran != 2 {
		t.Fatalf("a function registered after the stop ran %d times in all, want 2", ran)
	}
	stop.Stop()
	if ran != 2 {
		t.Fatalf("a third stop ran the function again: %d times in all, want 2", ran)
	}
}

func TestRelayBothDirectionsEndingAtTheSameTime(t *testing.T) {
	relayer := newTestRelayer(t, testkit.NewFakeClock(time.Time{}), nil)
	for i := 0; i < 200; i++ {
		g := newRig(t)
		res := startRelay(relayer, g, nil, time.Time{})
		write(t, g.client, "ab")
		write(t, g.upstream, "c")
		if read(t, g.upstream, 2) != "ab" || read(t, g.client, 1) != "c" {
			t.Fatalf("iteration %d: the relay did not pass the bytes", i)
		}
		start, errs := make(chan struct{}), make(chan error, 2)
		for _, c := range []*net.TCPConn{g.client, g.upstream} {
			go func() {
				<-start
				errs <- c.CloseWrite()
			}()
		}
		close(start)
		for j := 0; j < 2; j++ {
			if err := <-errs; err != nil {
				t.Fatalf("iteration %d: close write: %v", i, err)
			}
		}
		r := result(t, res)
		if (r.Reason != CloseClient && r.Reason != CloseUpstream) || r.Err != nil || r.ToUpstream != 2 || r.ToClient != 1 {
			t.Fatalf("iteration %d: result = %+v, want a clean close with 2 and 1 bytes", i, r)
		}
		for name, c := range g.ends() {
			if err := testkit.ExpectClosed(t, c, testkit.Wait); err != io.EOF {
				t.Fatalf("iteration %d: %s read ended with %v, want io.EOF", i, name, err)
			}
		}
	}
}

func TestRelayHalfCloseTimerFiringWhileTheSecondDirectionEnds(t *testing.T) {
	for i := 0; i < 100; i++ {
		g := newRig(t)
		clock := newNotifyClock()
		res := startRelay(newTestRelayer(t, clock, nil), g, nil, time.Time{})
		closeWrite(t, g.client)
		awaitArmed(t, clock)
		// The timer fires and the upstream ends its direction at once.
		fired := make(chan struct{})
		go func() {
			defer close(fired)
			clock.Advance(halfClose)
		}()
		// The error says that the timeout has reset this leg already.
		_ = g.upstream.CloseWrite()
		<-fired
		r := result(t, res)
		if (r.Reason != CloseClient && r.Reason != CloseHalfCloseTimeout) || r.Err != nil {
			t.Fatalf("iteration %d: result = %+v, want a clean close or the half-close timeout", i, r)
		}
		if n := clock.Pending(); n != 0 {
			t.Fatalf("iteration %d: %d timers still armed after the relay", i, n)
		}
	}
}

func TestRelayByteCountsAreExactOnAnErrorPath(t *testing.T) {
	g := newRig(t)
	res := startRelay(newTestRelayer(t, newNotifyClock(), nil), g, nil, time.Time{})
	up, down := string(pattern(1000)), string(pattern(10))
	write(t, g.client, up)
	write(t, g.upstream, down)
	if read(t, g.upstream, len(up)) != up || read(t, g.client, len(down)) != down {
		t.Fatalf("the relay did not pass the bytes")
	}
	abort(t, g.upstream)
	r := result(t, res)
	if r.Reason != CloseReset || r.ToUpstream != 1000 || r.ToClient != 10 {
		t.Errorf("result = %+v, want reset with 1000 bytes to the upstream and 10 to the client", r)
	}
}
