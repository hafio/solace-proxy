package proxy

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestSourceAllowed(t *testing.T) {
	v4 := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	v6 := []netip.Prefix{netip.MustParsePrefix("2001:db8::/32")}
	both := append(append([]netip.Prefix(nil), v4...), v6...)
	cases := []struct {
		name  string
		allow []netip.Prefix
		peer  string
		want  bool
	}{
		{"absent list allows every source", nil, "198.51.100.7", true},
		{"empty list allows every source", []netip.Prefix{}, "2001:db8::10", true},
		{"ipv4 inside the prefix", v4, "192.0.2.10", true},
		{"ipv4 outside the prefix", v4, "198.51.100.7", false},
		{"ipv6 inside the prefix", v6, "2001:db8::10", true},
		{"ipv6 against an ipv4 list", v4, "2001:db8::10", false},
		{"ipv4-mapped peer is unmapped before the match", v4, "::ffff:192.0.2.10", true},
		{"ipv4-mapped peer outside the prefix", v4, "::ffff:198.51.100.7", false},
		{"ipv4-mapped peer is not matched as ipv6", v6, "::ffff:192.0.2.10", false},
		{"zone is dropped before the match", v6, "2001:db8::10%eth0", true},
		{"second prefix matches", both, "2001:db8::10", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := sourceAllowed(tc.allow, netip.MustParseAddr(tc.peer))
			if got != tc.want {
				t.Fatalf("sourceAllowed(%v, %s) = %v, want %v", tc.allow, tc.peer, got, tc.want)
			}
		})
	}
}

func TestSourceAllowedUnreadablePeer(t *testing.T) {
	if !sourceAllowed(nil, netip.Addr{}) {
		t.Fatal("an empty list must allow a peer without an address")
	}
	if sourceAllowed([]netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")}, netip.Addr{}) {
		t.Fatal("a list must deny a peer whose address could not be read")
	}
}

// allowRig is a rig whose two listeners allow the documentation ranges and
// whose peers come through the PeerAddr hook.
func allowRig(t *testing.T) *pathRig {
	return newPathRig(t, func(c *pathConfig, _ int) {
		allow := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("2001:db8::/32")}
		c.listeners[0].AllowSources = allow
		c.listeners[1].AllowSources = allow
		c.hook = true
	})
}

func TestAllowListAdmitsListedPeers(t *testing.T) {
	g := allowRig(t)
	// An IPv4-mapped peer is unmapped and a zone is dropped before the match.
	peers := []string{"192.0.2.10", "2001:db8::10", "::ffff:192.0.2.10", "2001:db8::10%eth0"}
	for _, peer := range peers {
		c := g.connectFrom(bindPlain, peer)
		g.relays(c, g.upstream())
	}
	g.rejected("smf", 0, nil)
	if got := g.relayedCount("smf"); got != float64(len(peers)) {
		t.Fatalf("connections_total{relayed} = %v, want %d", got, len(peers))
	}
	// The registry holds the unmapped, zone-free address.
	for i, want := range []string{"192.0.2.10", "2001:db8::10", "192.0.2.10", "2001:db8::10"} {
		if got := g.reg.Conns()[i].Client.Addr().String(); got != want {
			t.Errorf("connection %d is registered from %s, want %s", i+1, got, want)
		}
	}
}

func TestAllowListResetsADeniedSourceBeforeEverythingElse(t *testing.T) {
	g := allowRig(t)
	// Twice on the plain listener, once on the SNI listener, where the reset
	// comes without a byte from the client: nothing is peeked.
	g.reset(g.connectFrom(bindPlain, "198.51.100.7"))
	g.reset(g.connectFrom(bindPlain, "::ffff:198.51.100.7"))
	g.reset(g.connectFrom(bindSNI, "2001:db9::1"))
	g.wait()

	g.rejected("smf", 0, map[model.RejectReason]float64{model.RejectSourceDenied: 2})
	g.rejected("tls", 0, map[model.RejectReason]float64{model.RejectSourceDenied: 1})
	for _, listener := range []string{"smf", "tls"} {
		if got := g.relayedCount(listener); got != 0 {
			t.Errorf("connections_total{%s,relayed} = %v, want 0", listener, got)
		}
		// No cap was taken: the gauge of the listener was never touched.
		if _, ok := g.rec.Gauge(model.GaugeConnectionsOpen, listener); ok {
			t.Errorf("connections_open{%s} was set for a denied source", listener)
		}
	}
	if n := len(g.dialer.dials()); n != 0 {
		t.Fatalf("%d dials for denied sources, want none", n)
	}
	if got := g.reg.OpenTotal(); got != 0 {
		t.Fatalf("%d connections admitted, want 0", got)
	}
	if got := g.h.peekSlots("tls").Load(); got != 0 {
		t.Fatalf("%d peek slots taken, want 0", got)
	}
	if got := g.rec.Counter(model.CounterSNIPeek, "tls", "not-tls"); got != 0 {
		t.Fatalf("a denied source was peeked: sni_peek_total{not-tls} = %v", got)
	}
	// The line goes through the rate limiter: one per listener and reason.
	denied := 0
	for _, line := range g.log.lines() {
		if strings.Contains(line, "reason=source-denied") {
			denied++
		}
	}
	if denied != 2 {
		t.Fatalf("%d source-denied lines for three resets on two listeners, want 2: %q", denied, g.log.lines())
	}
}

func TestEmptyAllowListAllowsEverySource(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, _ int) { c.hook = true })
	for _, peer := range []string{"203.0.113.9", "2001:db8:ffff::1"} {
		c := g.connectFrom(bindPlain, peer)
		g.relays(c, g.upstream())
	}
	g.rejected("smf", 0, nil)
}

func TestDefaultPeerHookIsTheRemoteAddress(t *testing.T) {
	g := newPathRig(t, func(c *pathConfig, port int) {
		loopback := plainListener("smf", bindPlain, port)
		loopback.AllowSources = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		docs := plainListener("web", bindOther, port)
		docs.AllowSources = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
		c.listeners = []model.ListenerSpec{loopback, docs}
	})
	// Without a hook the peer is the connection's remote address, loopback.
	c := g.connect(bindPlain)
	g.relays(c, g.upstream())
	if got := g.reg.Conns()[0].Client.String(); got != c.LocalAddr().String() {
		t.Fatalf("the connection is registered from %s, want the client's address %s", got, c.LocalAddr())
	}
	g.reset(g.connect(bindOther))
	g.rejected("smf", 0, nil)
	g.rejected("web", 0, map[model.RejectReason]float64{model.RejectSourceDenied: 1})
}

func TestReloadAppliesANewAllowListToNewConnectionsOnly(t *testing.T) {
	g := newPathRig(t, nil)
	client, up := g.established()
	// The reload: the same bind, a list that leaves loopback out.
	listeners := append([]model.ListenerSpec(nil), g.cfg.listeners...)
	listeners[0].AllowSources = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	next, err := NewRouteTables(listeners, g.nodeSpecs())
	if err != nil {
		t.Fatalf("NewRouteTables: %v", err)
	}
	g.store.Swap(next.WithSettings(g.cfg.settings))
	g.reset(g.connect(bindPlain))
	g.rejected("smf", 0, map[model.RejectReason]float64{model.RejectSourceDenied: 1})
	// The established connection is left alone (design 6.2, 7).
	g.relays(client, up)
}
