package proxy

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func addrs(list ...string) []netip.Addr {
	out := make([]netip.Addr, len(list))
	for i, a := range list {
		out[i] = netip.MustParseAddr(a)
	}
	return out
}

func TestDialOrderPutsTheLastGoodAddressFirst(t *testing.T) {
	all := addrs("192.0.2.1", "192.0.2.2", "192.0.2.3")
	last := func(a string) *netip.Addr {
		v := netip.MustParseAddr(a)
		return &v
	}
	for _, tc := range []struct {
		name string
		last *netip.Addr
		want []netip.Addr
	}{
		{"no last good", nil, all},
		{"last good in the middle", last("192.0.2.2"), addrs("192.0.2.2", "192.0.2.1", "192.0.2.3")},
		{"last good first already", last("192.0.2.1"), all},
		{"last good left the snapshot", last("192.0.2.9"), all},
	} {
		got := dialOrder(all, tc.last)
		if len(got) != len(tc.want) {
			t.Fatalf("%s: dialOrder = %v, want %v", tc.name, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: dialOrder = %v, want %v", tc.name, got, tc.want)
			}
		}
	}
	if got := dialOrder(nil, last("192.0.2.1")); len(got) != 0 {
		t.Fatalf("dialOrder without addresses = %v, want none", got)
	}
}

func TestDialErrorReason(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want model.DialErrorReason
	}{
		{"port exhausted", asNet("connect", errnoAddrNotAvail), model.DialPortExhausted},
		{"dial timeout", &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, model.DialTimeout},
		{"handshake deadline", &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}, model.DialTimeout},
		{"anything else", errors.New("no route to host"), model.DialOther},
	} {
		if got := dialErrorReason(tc.err); got != tc.want {
			t.Errorf("dialErrorReason(%s) = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestDialerDialsWithTheSpec(t *testing.T) {
	backend := testkit.Listen(t)
	spec := model.DialSpec{
		Addr:      netip.MustParseAddrPort(testkit.Addr(backend)),
		Timeout:   testkit.Wait,
		Keepalive: model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3},
		LocalIP:   netip.MustParseAddr("127.0.0.1"),
	}
	c, err := NewDialer().DialContext(context.Background(), spec)
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	local := netip.MustParseAddrPort(c.LocalAddr().String())
	if local.Addr() != spec.LocalIP || local.Port() == 0 {
		t.Fatalf("dialled from %s, want %s with a port the kernel picked", local, spec.LocalIP)
	}
	up := testkit.Accept(t, backend, testkit.Wait)
	if up.RemoteAddr().String() != c.LocalAddr().String() {
		t.Fatalf("the backend accepted %s, want %s", up.RemoteAddr(), c.LocalAddr())
	}
}

func TestDialFailureResetsAndCountsItsReason(t *testing.T) {
	g := newPathRig(t, nil)
	for _, tc := range []struct {
		reason model.DialErrorReason
		err    error
	}{
		{model.DialPortExhausted, asNet("connect", errnoAddrNotAvail)},
		{model.DialTimeout, &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}},
		{model.DialOther, errors.New("no route to host")},
	} {
		g.dialer.set(func(d *scriptDialer) { d.fail = func(model.DialSpec) error { return tc.err } })
		g.reset(g.connect(bindPlain))
		if got := g.dialErrors("smf", tc.reason); got != 1 {
			t.Errorf("dial_errors_total{%s} = %v, want 1", tc.reason, got)
		}
	}
	g.rejected("smf", 3, map[model.RejectReason]float64{model.RejectDialFailed: 3})
	if got := g.relayedCount("smf"); got != 0 {
		t.Fatalf("connections_total{relayed} = %v, want 0", got)
	}
	// The place under the caps is given back when the path returns.
	g.wait()
	if got := g.reg.OpenTotal(); got != 0 {
		t.Fatalf("%d connections open after the failed dials, want 0", got)
	}
	if got := g.log.String(); !strings.Contains(got, "reason=dial-failed") || !strings.Contains(got, "node=dc1/a") ||
		!strings.Contains(got, "dial 127.0.0.1:") {
		t.Fatalf("the reject line lacks the reason, the node or the address: %q", got)
	}
}

func TestDialRefusedByTheNode(t *testing.T) {
	// A port that nothing listens on: the listener is closed again.
	gone := testkit.Listen(t)
	port := backendPort(gone)
	_ = gone.Close()
	g := newPathRig(t, func(c *pathConfig, _ int) {
		c.listeners = []model.ListenerSpec{plainListener("smf", bindPlain, port)}
	})
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectDialFailed: 1})
	if got := g.dialErrors("smf", model.DialRefused); got != 1 {
		t.Fatalf("dial_errors_total{refused} = %v, want 1", got)
	}
}

func TestDialOfANodeWithoutAddressFails(t *testing.T) {
	g := newPathRig(t, nil)
	g.publish(time.Time{}, model.DialOutcome(node("ghost"), time.Time{}, ""))
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectDialFailed: 1})
	if got := g.dialErrors("smf", model.DialOther); got != 1 {
		t.Fatalf("dial_errors_total{other} = %v, want 1", got)
	}
	if n := len(g.dialer.dials()); n != 0 {
		t.Fatalf("%d dials for a node without an address, want none", n)
	}
}

func TestDialThatReturnsNoTCPConnectionFails(t *testing.T) {
	g := newPathRig(t, nil)
	near, far := net.Pipe()
	t.Cleanup(func() { _ = near.Close() })
	g.dialer.set(func(d *scriptDialer) { d.conn = far })
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectDialFailed: 1})
	if got := g.dialErrors("smf", model.DialOther); got != 1 {
		t.Fatalf("dial_errors_total{other} = %v, want 1", got)
	}
}

func TestDialUsesTheNodesPortOverride(t *testing.T) {
	override := testkit.Listen(t)
	g := newPathRig(t, func(c *pathConfig, port int) {
		l := plainListener("smf", bindPlain, port)
		l.PortOverride = map[model.NodeID]int{node("a"): backendPort(override)}
		c.listeners = []model.ListenerSpec{l, plainListener("web", bindOther, port)}
	})
	c := g.connect(bindPlain)
	up := tcp(t, testkit.Accept(t, override, testkit.Wait))
	g.relays(c, up)
	// A listener without an override for the node dials backend_port.
	other := g.connect(bindOther)
	g.relays(other, g.upstream())
	dials := g.dialer.dials()
	if len(dials) != 2 || int(dials[0].Addr.Port()) != backendPort(override) || int(dials[1].Addr.Port()) != backendPort(g.backend) {
		t.Fatalf("dials = %+v, want the override port and then backend_port", dials)
	}
	if dials[0].Timeout != g.cfg.settings.Limits.DialTimeout || dials[0].Keepalive != g.cfg.settings.Keepalive.Upstream {
		t.Fatalf("dial spec %+v does not carry dial_timeout and the upstream keepalive", dials[0])
	}
	if dials[0].LocalIP.IsValid() || dials[0].Control != nil {
		t.Fatalf("a standard listener sets a local address or a control hook: %+v", dials[0])
	}
}

func TestDialTriesTheAddressesLastGoodFirst(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, _ int) {
		c.nodes = []model.NodeView{nodeView("a", "192.0.2.1", "127.0.0.1")}
	})
	dead := netip.MustParseAddr("192.0.2.1")
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(spec model.DialSpec) error {
			if spec.Addr.Addr() == dead {
				return errors.New("no route to host")
			}
			return nil
		}
	})
	g.publish(time.Time{}, model.DialOutcome(node("a"), time.Time{}, ""))
	// The first connection falls through to the second address; the next one
	// starts with it.
	for i := 0; i < 2; i++ {
		c := g.connect(bindPlain)
		g.relays(c, g.upstream())
	}
	var got []string
	for _, d := range g.dialer.dials() {
		got = append(got, d.Addr.Addr().String())
	}
	if want := "192.0.2.1 127.0.0.1 127.0.0.1"; strings.Join(got, " ") != want {
		t.Fatalf("dialled %v, want %s", got, want)
	}
	if got := g.dialErrors("smf", model.DialOther); got != 1 {
		t.Fatalf("dial_errors_total{other} = %v, want 1: only the failed address counts", got)
	}
	g.rejected("smf", 0, nil)
}

func TestDialStopsAtTheHandshakeDeadline(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, _ int) {
		c.nodes = []model.NodeView{nodeView("a", "192.0.2.1", "192.0.2.2")}
	})
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(model.DialSpec) error {
			// The dial takes longer than the rest of the handshake.
			g.clock.Advance(2 * time.Minute)
			return &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}
		}
	})
	g.publish(time.Time{}, model.DialOutcome(node("a"), time.Time{}, ""))
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 1, map[model.RejectReason]float64{model.RejectHandshakeTimeout: 1})
	if n := len(g.dialer.dials()); n != 1 {
		t.Fatalf("%d dials, want 1: the second address is past the handshake deadline", n)
	}
	if got := g.dialErrors("smf", model.DialTimeout); got != 1 {
		t.Fatalf("dial_errors_total{timeout} = %v, want 1", got)
	}
	if got := g.log.String(); !strings.Contains(got, "not tried, the handshake deadline has passed") {
		t.Fatalf("the reject line does not name the address that was not tried: %q", got)
	}
}
