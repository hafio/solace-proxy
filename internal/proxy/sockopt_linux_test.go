package proxy

import (
	"math"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// option reads one integer socket option back with getsockopt.
func option(t *testing.T, c *net.TCPConn, level, name int) int {
	t.Helper()
	rc, err := c.SyscallConn()
	if err != nil {
		t.Fatalf("SyscallConn: %v", err)
	}
	var v int
	var gerr error
	if err := rc.Control(func(fd uintptr) {
		v, gerr = syscall.GetsockoptInt(int(fd), level, name)
	}); err != nil {
		t.Fatalf("Control: %v", err)
	}
	if gerr != nil {
		t.Fatalf("getsockopt(%d, %d): %v", level, name, gerr)
	}
	return v
}

// userTimeoutMs reads TCP_USER_TIMEOUT back, in milliseconds.
func userTimeoutMs(t *testing.T, c *net.TCPConn) int {
	t.Helper()
	return option(t, c, syscall.IPPROTO_TCP, tcpUserTimeout)
}

// setBothLegs applies the keepalive block to the proxy's two legs, as the
// connection path does.
func setBothLegs(t *testing.T, g *rig, ka model.KeepaliveSpec) {
	t.Helper()
	if err := SetLegOptions(g.pc, ka.Client, ka.UserTimeoutFor(ka.Client)); err != nil {
		t.Fatalf("client leg: %v", err)
	}
	if err := SetLegOptions(g.pu, ka.Upstream, ka.UserTimeoutFor(ka.Upstream)); err != nil {
		t.Fatalf("upstream leg: %v", err)
	}
}

func TestUserTimeoutDefaultIs10000msOnBothLegs(t *testing.T) {
	g := newRig(t)
	setBothLegs(t, g, defaultKeepalive())
	if c, u := userTimeoutMs(t, g.pc), userTimeoutMs(t, g.pu); c != 10000 || u != 10000 {
		t.Errorf("TCP_USER_TIMEOUT = client %d ms, upstream %d ms, want 10000 on both", c, u)
	}
}

func TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(t *testing.T) {
	for _, tc := range []struct {
		name         string
		change       func(ka *model.KeepaliveSpec)
		client, upst int
	}{
		{"default keepalive", func(*model.KeepaliveSpec) {}, 30000, 30000},
		{"client idle 20s", func(ka *model.KeepaliveSpec) { ka.Client.Idle = 20 * time.Second }, 35000, 30000},
		{"upstream interval 7s", func(ka *model.KeepaliveSpec) { ka.Upstream.Interval = 7 * time.Second }, 30000, 36000},
		{"client count 5", func(ka *model.KeepaliveSpec) { ka.Client.Count = 5 }, 40000, 30000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newRig(t)
			ka := defaultKeepalive()
			ka.UserTimeoutAuto = true
			tc.change(&ka)
			setBothLegs(t, g, ka)
			if c, u := userTimeoutMs(t, g.pc), userTimeoutMs(t, g.pu); c != tc.client || u != tc.upst {
				t.Errorf("TCP_USER_TIMEOUT = client %d ms, upstream %d ms, want %d and %d", c, u, tc.client, tc.upst)
			}
		})
	}
}

func TestUserTimeoutZeroLeavesTheOptionUnset(t *testing.T) {
	g := newRig(t)
	ka := defaultKeepalive()
	ka.UserTimeout = 0
	setBothLegs(t, g, ka)
	if c, u := userTimeoutMs(t, g.pc), userTimeoutMs(t, g.pu); c != 0 || u != 0 {
		t.Errorf("TCP_USER_TIMEOUT = client %d ms, upstream %d ms, want it unset (0) on both", c, u)
	}
}

func TestSetLegOptionsSetsTheKeepaliveOfTheLeg(t *testing.T) {
	g := newRig(t)
	ka := defaultKeepalive()
	ka.Upstream = model.KeepaliveLeg{Idle: 40 * time.Second, Interval: 9 * time.Second, Count: 6}
	setBothLegs(t, g, ka)
	for _, tc := range []struct {
		name                  string
		c                     *net.TCPConn
		idle, interval, count int
	}{{"client leg", g.pc, 15, 5, 3}, {"upstream leg", g.pu, 40, 9, 6}} {
		on := option(t, tc.c, syscall.SOL_SOCKET, syscall.SO_KEEPALIVE)
		idle := option(t, tc.c, syscall.IPPROTO_TCP, syscall.TCP_KEEPIDLE)
		interval := option(t, tc.c, syscall.IPPROTO_TCP, syscall.TCP_KEEPINTVL)
		count := option(t, tc.c, syscall.IPPROTO_TCP, syscall.TCP_KEEPCNT)
		if on == 0 || idle != tc.idle || interval != tc.interval || count != tc.count {
			t.Errorf("%s: keepalive on=%d %d s / %d s / %d, want on and %d s / %d s / %d",
				tc.name, on, idle, interval, count, tc.idle, tc.interval, tc.count)
		}
	}
}

func TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(t *testing.T) {
	g := newRig(t)
	if err := g.pc.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// On a closed connection neither option can be set: the keepalive error
	// does not end the call, and both errors are reported (E60).
	ka := defaultKeepalive()
	err := SetLegOptions(g.pc, ka.Client, ka.UserTimeoutFor(ka.Client))
	if err == nil {
		t.Fatal("SetLegOptions on a closed connection = nil, want both errors")
	}
	for _, want := range []string{"set keepalive 15s / 5s / 3", "set TCP_USER_TIMEOUT to 10000 ms"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("SetLegOptions on a closed connection = %v, want it to name %q", err, want)
		}
	}
}

func TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(t *testing.T) {
	for d, want := range map[time.Duration]int{
		500 * time.Microsecond:  1,
		1500 * time.Microsecond: 2,
		time.Second:             1000,
		maxUserTimeout:          math.MaxInt32,
	} {
		g := newRig(t)
		if err := SetUserTimeout(g.pc, d); err != nil {
			t.Errorf("SetUserTimeout(%v) = %v, want nil", d, err)
			continue
		}
		if got := userTimeoutMs(t, g.pc); got != want {
			t.Errorf("SetUserTimeout(%v) set %d ms, want %d", d, got, want)
		}
	}
}

func TestSetUserTimeoutRefusesAValueTheKernelCannotTake(t *testing.T) {
	g := newRig(t)
	for _, d := range []time.Duration{-time.Second, maxUserTimeout + 1, math.MaxInt64} {
		err := SetUserTimeout(g.pc, d)
		if err == nil || !strings.Contains(err.Error(), "is outside 1ms to") {
			t.Errorf("SetUserTimeout(%v) = %v, want an error naming the range", d, err)
		}
	}
	if got := userTimeoutMs(t, g.pc); got != 0 {
		t.Errorf("TCP_USER_TIMEOUT = %d ms after refused values, want it unset", got)
	}
}

func TestSetUserTimeoutReportsASocketItCannotReach(t *testing.T) {
	t.Run("closed connection", func(t *testing.T) {
		g := newRig(t)
		if err := g.pc.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
		err := SetUserTimeout(g.pc, 10*time.Second)
		if err == nil || !strings.Contains(err.Error(), "set TCP_USER_TIMEOUT to 10000 ms: reach the socket") {
			t.Errorf("SetUserTimeout on a closed connection = %v, want an error naming the step", err)
		}
	})
	t.Run("connection without a socket", func(t *testing.T) {
		err := SetUserTimeout(new(net.TCPConn), 10*time.Second)
		if err == nil || !strings.Contains(err.Error(), "get the raw connection") {
			t.Errorf("SetUserTimeout on an empty connection = %v, want an error naming the step", err)
		}
	})
	t.Run("option the kernel refuses", func(t *testing.T) {
		g := newRig(t)
		err := setTCPOption(g.pc, -1, 1)
		if err == nil || !strings.Contains(err.Error(), "setsockopt(IPPROTO_TCP, -1, 1)") {
			t.Errorf("setTCPOption with an unknown option = %v, want the setsockopt error", err)
		}
	})
}
