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

func TestDialShare(t *testing.T) {
	for _, tc := range []struct {
		name          string
		timeout, left time.Duration
		remaining     int
		want          time.Duration
	}{
		{"one address: dial_timeout", 5 * time.Second, time.Minute, 1, 5 * time.Second},
		{"one address: clamped to the time left", 5 * time.Second, 3 * time.Second, 1, 3 * time.Second},
		{"two addresses: the share is above dial_timeout", 5 * time.Second, time.Minute, 2, 5 * time.Second},
		{"two addresses: half of the time left", 5 * time.Second, 3 * time.Second, 2, 1500 * time.Millisecond},
		{"three addresses: a third of the time left", 5 * time.Second, 3 * time.Second, 3, time.Second},
		{"the share never rounds to 0, which would mean no timeout", 5 * time.Second, time.Nanosecond, 2, time.Nanosecond},
	} {
		if got := dialShare(tc.timeout, tc.left, tc.remaining); got != tc.want {
			t.Errorf("%s: dialShare(%v, %v, %d) = %v, want %v", tc.name, tc.timeout, tc.left, tc.remaining, got, tc.want)
		}
	}
}

func TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, _ int) {
		c.nodes = []model.NodeView{nodeView("a", "127.0.0.1", "192.0.2.1")}
		c.settings.Limits.HandshakeTimeout = 10 * time.Second
	})
	dead, healthy := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("127.0.0.1")
	// The address that connected last is blackholed now.
	nd := g.h.node(node("a"))
	nd.lastGood.Store(&dead)
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(spec model.DialSpec) error {
			if spec.Addr.Addr() != dead {
				return nil
			}
			// A blackholed address: the dial takes all the time it is given.
			g.clock.Advance(spec.Timeout)
			return &net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}
		}
	})

	// A slow hello leaves 3 s of the handshake for the dial, less than
	// dial_timeout (5 s). The blackholed address is tried first and gets half
	// of that, so the healthy one is still dialled, with the rest (E60).
	h := hello(t, hostSNI)
	c := g.connect(bindSNI)
	g.awaitPeeks("tls", 1)
	g.clock.Advance(7 * time.Second)
	write(t, c, string(h))
	up := g.upstream()
	if got := read(t, up, len(h)); got != string(h) {
		t.Fatal("the upstream did not get the peeked hello unchanged")
	}
	g.relays(c, up)

	// The failed address is no longer the last good one: the next connection
	// starts with the healthy address. With the whole handshake left, its
	// share is above dial_timeout, which caps it.
	next := g.connect(bindPlain)
	g.relays(next, g.upstream())

	dials := g.dialer.dials()
	want := []struct {
		addr    netip.Addr
		timeout time.Duration
	}{
		{dead, 1500 * time.Millisecond},
		{healthy, 1500 * time.Millisecond},
		{healthy, 5 * time.Second},
	}
	if len(dials) != len(want) {
		t.Fatalf("%d dials (%+v), want %d", len(dials), dials, len(want))
	}
	for i, w := range want {
		if dials[i].Addr.Addr() != w.addr || dials[i].Timeout != w.timeout {
			t.Errorf("dial %d = %s with timeout %v, want %s with %v", i+1, dials[i].Addr.Addr(), dials[i].Timeout, w.addr, w.timeout)
		}
	}
	if last := nd.lastGood.Load(); last == nil || *last != healthy {
		t.Fatalf("last good address = %v, want %s", last, healthy)
	}
	if got := g.dialErrors("tls", model.DialTimeout); got != 1 {
		t.Fatalf("dial_errors_total{tls,timeout} = %v, want 1: only the blackholed address counts", got)
	}
	g.rejected("tls", 0, nil)
	g.rejected("smf", 0, nil)
}

func TestDialClearsTheLastGoodAddressOnlyWhenItFails(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, _ int) {
		c.nodes = []model.NodeView{nodeView("a", "192.0.2.1", "192.0.2.2")}
	})
	first, second := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("192.0.2.2")
	gone := netip.MustParseAddr("192.0.2.9")
	nd := g.h.node(node("a"))
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(model.DialSpec) error { return errors.New("no route to host") }
	})

	// An address that left the snapshot is not dialled, so no failure is its
	// own: it stays.
	nd.lastGood.Store(&gone)
	g.reset(g.connect(bindPlain))
	if last := nd.lastGood.Load(); last == nil || *last != gone {
		t.Fatalf("last good address = %v after dials to other addresses failed, want %s", last, gone)
	}

	// The address that connected last fails: it is cleared, and the next
	// connection dials in snapshot order.
	nd.lastGood.Store(&second)
	g.reset(g.connect(bindPlain))
	if last := nd.lastGood.Load(); last != nil {
		t.Fatalf("last good address = %s after the dial to it failed, want none", *last)
	}
	g.reset(g.connect(bindPlain))

	// Another connection connects to the first address while this one fails
	// at the last good one: the clear is a compare-and-swap and leaves the
	// newer value.
	nd.lastGood.Store(&second)
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(spec model.DialSpec) error {
			if spec.Addr.Addr() == second {
				nd.lastGood.Store(&first)
			}
			return errors.New("no route to host")
		}
	})
	g.reset(g.connect(bindPlain))
	if last := nd.lastGood.Load(); last == nil || *last != first {
		t.Fatalf("last good address = %v, want %s: the value another connection stored", last, first)
	}

	var got []string
	for _, d := range g.dialer.dials() {
		got = append(got, d.Addr.Addr().String())
	}
	want := "192.0.2.1 192.0.2.2 192.0.2.2 192.0.2.1 192.0.2.1 192.0.2.2 192.0.2.2 192.0.2.1"
	if strings.Join(got, " ") != want {
		t.Fatalf("dialled %v, want %s", got, want)
	}
	g.rejected("smf", 4, map[model.RejectReason]float64{model.RejectDialFailed: 4})
}

func TestFailedDialsGiveTheirDialSlotBack(t *testing.T) {
	const slots = 2
	g := newPathRig(t, func(c *pathConfig, _ int) { c.settings.Limits.MaxDialsPerNode = slots })
	g.dialer.set(func(d *scriptDialer) {
		d.fail = func(model.DialSpec) error { return errors.New("no route to host") }
	})
	// More failed dials in a row than the node has slots: a slot that a
	// failed dial kept would refuse the later ones with dial-slots.
	const failed = slots + 2
	for i := 0; i < failed; i++ {
		g.reset(g.connect(bindPlain))
	}
	g.rejected("smf", failed, map[model.RejectReason]float64{model.RejectDialFailed: failed})
	if got := g.dialSlots("a"); got != 0 {
		t.Fatalf("%d dial slots taken after %d failed dials, want 0", got, failed)
	}
	g.dialer.set(func(d *scriptDialer) { d.fail = nil })
	client, up := g.established()
	g.relays(client, up)
	if got := g.dialSlots("a"); got != 0 {
		t.Fatalf("%d dial slots taken once the dial has connected, want 0", got)
	}
}
