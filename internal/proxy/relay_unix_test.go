//go:build unix

package proxy

import (
	"errors"
	"io"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

// A peer that sent its FIN and then reset: the kernel sets EPIPE on the
// proxy's socket, and the relay learns of it at its next write (F-G7).
func TestRelayResetAfterAHalfCloseIsAReset(t *testing.T) {
	g := newRig(t)
	clock := newNotifyClock()
	res := startRelay(newTestRelayer(t, clock, nil), g, nil, time.Time{})
	closeWrite(t, g.client)
	if err := testkit.ExpectClosed(t, g.upstream, testkit.Wait); err != io.EOF {
		t.Fatalf("upstream read ended with %v, want io.EOF", err)
	}
	awaitArmed(t, clock)
	abort(t, g.client)
	// The upstream writes until the relay has met the reset on the client leg.
	var r RelayResult
	for done := false; !done; {
		select {
		case r = <-res:
			done = true
		default:
			if err := g.upstream.SetWriteDeadline(time.Now().Add(testkit.Wait)); err != nil {
				t.Fatalf("set write deadline: %v", err)
			}
			// A write error says that the relay has reset this leg already.
			_, _ = g.upstream.Write([]byte("x"))
		}
	}
	if r.Reason != CloseReset || !errors.Is(r.Err, syscall.EPIPE) {
		t.Errorf("result = %+v, want %s with EPIPE", r, CloseReset)
	}
}

// A half close that cannot be passed on because the peer reset the leg
// before it: ENOTCONN from CloseWrite is a reset, not an error.
func TestRelayHalfCloseOnAResetLegIsAReset(t *testing.T) {
	g := newRig(t)
	abort(t, g.upstream)
	// The proxy's upstream socket has taken the reset; nothing reads it again.
	if err := testkit.ExpectClosed(t, g.pu, testkit.Wait); !IsReset(err) {
		t.Fatalf("proxy read ended with %v, want a reset", err)
	}
	release := make(chan struct{})
	cp := func(dst, src *net.TCPConn) (int64, error) {
		if dst == g.pu {
			return io.Copy(dst, src)
		}
		// The direction that reads the reset leg stays out of the way.
		<-release
		return 0, nil
	}
	res := startRelay(newTestRelayer(t, newNotifyClock(), cp), g, nil, time.Time{})
	closeWrite(t, g.client)
	// The failed half close resets the client.
	if err := testkit.ExpectClosed(t, g.client, testkit.Wait); !IsReset(err) {
		t.Errorf("client read ended with %v, want a reset", err)
	}
	close(release)
	r := result(t, res)
	if r.Reason != CloseReset || !errors.Is(r.Err, syscall.ENOTCONN) {
		t.Errorf("result = %+v, want %s with ENOTCONN", r, CloseReset)
	}
}
