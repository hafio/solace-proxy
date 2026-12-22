package integration

// The role-targeted listeners of design 5, end to end: the standby slots of a
// VPN and of an ha group in the scenarios of scenarios.md 4.6 and beside the
// default route in SC15 and SC35, a route that names a site, and the slots of
// a pinned VPN. The helpers of the scenarios are in scenarios_test.go and
// scenarios_dr_test.go. The fake backend of a standby node accepts and says
// its name where a real one rejects (F-H10), so a test sees where the proxy
// sent the connection.

import (
	"crypto/tls"
	"crypto/x509"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// scRoleYAML is listenerYAML with a target; selector is "site/node". vpn is
// empty in ha mode and for a selector that names a site.
func scRoleYAML(name string, index int, vpn, selector string) string {
	site, node, _ := strings.Cut(selector, "/")
	return strings.TrimSuffix(listenerYAML(name, index, vpn), " }\n") + ", target: { site: " + site + ", node: " + node + " } }\n"
}

// scHAMgmt is scHA with a second listener, mgmt, that targets the standby
// node (scenarios.md 4.6).
func scHAMgmt(t *testing.T) *harness {
	t.Helper()
	nodes := []string{"a1", "a2"}
	h := startHarness(t, options{
		config: configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, ""), scRoleYAML("mgmt", 1, "", "active/standby")),
		nodes:  nodes,
	})
	h.Step()
	h.Zero()
	scNode(h, "smf", "a1")
	scNode(h, "mgmt", "a2")
	return h
}

// scSlots starts a dr group with the VPN orders, active at site A: the
// listener orders has the default slot, and each of the given slots has a
// listener named after it (standby/active is standby-active).
func scSlots(t *testing.T, nodes []string, slots ...string) *harness {
	t.Helper()
	listeners := []string{listenerYAML("orders", 0, "orders")}
	for i, slot := range slots {
		listeners = append(listeners, scRoleYAML(strings.ReplaceAll(slot, "/", "-"), i+1, "orders", slot))
	}
	h := startHarness(t, options{config: configYAML(model.ModeDR, nodes, []string{"orders"}, listeners...), nodes: nodes})
	h.Step()
	h.Zero()
	scResult(h, "orders", "resolved", "site-a", "site-b")
	return h
}

// scNoStandby requires that the listener's route is refused because its slot
// has no node.
func scNoStandby(h *harness, listener string) {
	h.t.Helper()
	scRoute(h, listener, model.RouteState(model.ReasonStandbyUnavailable), "")
	h.ExpectReset(listener, model.RejectStandbyUnavailable)
}

// SC15 for an active/standby route: the standby node or the active node stops
// answering SEMP.
func TestIntegrationSC15StandbySlot(t *testing.T) {
	// The standby is UNKNOWN after 6 s and there is no hold for it (R14 holds
	// the target of the site only): standby-unavailable from then on, past the
	// time at which a hold would end, until its first answer.
	for _, tc := range []struct {
		name        string
		fault, back func(h *harness)
	}{
		{"the standby refuses connections", func(h *harness) { h.SEMPDown("a2") }, func(h *harness) { h.SEMPUp("a2") }},
		{"the standby gives no answer", func(h *harness) { h.Hang("a2") }, func(h *harness) { h.Answer("a2") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := scHAMgmt(t)
			established := h.ExpectNode("mgmt", "a2")
			tc.fault(h)

			// One miss of two: a2 is still NOT_ACTIVE.
			h.At(scSec(3))
			scRoute(h, "mgmt", model.RouteStateDial, "site-a/a2")
			scNode(h, "mgmt", "a2")

			scEvery(h, 6, 24, func() {
				t.Helper()
				h.ExpectVerdict("a2", "unknown", false)
				scNoStandby(h, "mgmt")
				scNode(h, "smf", "a1")
			})

			// An N sets NOT_ACTIVE at once (R10).
			tc.back(h)
			h.At(scSec(27))
			h.ExpectVerdict("a2", "not-active", false)
			scNode(h, "mgmt", "a2")
			scNoRejects(h, "smf")
			established.ExpectRelays()
		})
	}

	// The active node is silent: a2 stays the standby of the held a1, and its
	// route ends with the hold (R23 row 8), at the deadline itself (R24).
	t.Run("the active node gives no answer", func(t *testing.T) {
		h := scHAMgmt(t)
		h.Hang("a1")
		h.At(scSec(3))
		scRoute(h, "mgmt", model.RouteStateDial, "site-a/a2")
		scEvery(h, 6, 18, func() {
			t.Helper()
			h.ExpectSite("site-a", "held", "a1", "")
			scRoute(h, "mgmt", model.RouteStateHeld, "site-a/a2")
			scNode(h, "mgmt", "a2")
			scNode(h, "smf", "a1")
		})
		publish := scOpenTick(h)
		h.ExpectReset("mgmt", model.RejectSignalLost)
		publish()
		scEvery(h, 21, 27, func() {
			t.Helper()
			h.ExpectSite("site-a", "unresolved", "", "signal-lost")
			h.ExpectReset("mgmt", model.RejectSignalLost)
		})
		h.Answer("a1")
		h.At(scSec(30))
		h.ExpectReset("mgmt", model.RejectSignalLost)
		h.At(scSec(33))
		h.ExpectSite("site-a", "resolved", "a1", "")
		scNode(h, "mgmt", "a2")
	})
}

// SC56, an active/standby route over the controlled failover of SC4: it goes
// to the node that is not active, before and after (R15).
func TestIntegrationSC56FollowsAnHAFailover(t *testing.T) {
	h := scHAMgmt(t)
	established := h.ExpectNode("mgmt", "a2")
	h.Standby("a1")

	// a1 is the suspect target for one round: -> a2.
	h.At(scSec(3))
	h.ExpectVerdict("a1", "active", true)
	scNode(h, "mgmt", "a2")

	h.At(scSec(4))
	h.Active("a2")

	// No node is confirmed (R23 row 5).
	h.At(scSec(6))
	h.ExpectSite("site-a", "unresolved", "", "none-active")
	h.ExpectReset("mgmt", model.RejectNoneActive)

	// a2 is confirmed: the two routes have changed places.
	scEvery(h, 9, 12, func() {
		t.Helper()
		h.ExpectSite("site-a", "resolved", "a2", "")
		scRoute(h, "mgmt", model.RouteStateDial, "site-a/a1")
		scNode(h, "mgmt", "a1")
		scNode(h, "smf", "a2")
	})
	established.ExpectRelays()
}

// SC57, the slots of the standby site.
func TestIntegrationSC57StandbySiteSlots(t *testing.T) {
	slots := []string{"active/standby", "standby/active", "standby/standby"}
	nodes := []string{"a1", "a2", "b1", "b2"}

	// The switchover of SC32: B's Standby becomes Up, and A is the standby
	// site (R21 rule 2).
	t.Run("the route follows a DR switchover", func(t *testing.T) {
		h := scSlots(t, nodes, slots...)
		scNode(h, "active-standby", "a2")
		scNode(h, "standby-standby", "b2")
		established := h.ExpectNode("standby-active", "b1")

		h.Demote("orders", "site-a")
		scEvery(h, 3, 9, func() {
			t.Helper()
			scValues(h, "orders", "standby", "standby")
			// No active site, so no standby site either (R23 row 3).
			for _, l := range []string{"orders", "active-standby", "standby-active", "standby-standby"} {
				h.ExpectReset(l, model.RejectNoneActive)
			}
		})
		h.Promote("orders", "site-b")
		scEvery(h, 12, 15, func() {
			t.Helper()
			scResult(h, "orders", "resolved", "site-b", "site-a")
			scNode(h, "orders", "b1")
			scNode(h, "active-standby", "b2")
			scNode(h, "standby-active", "a1")
			scNode(h, "standby-standby", "a2")
		})
		established.ExpectRelays()
	})

	// Promotion before demotion: the slots follow the held picture until the
	// deadline of the conflict, then dr-conflict (R30 point 3, R23 row 2).
	t.Run("a DR conflict hold keeps the picture", func(t *testing.T) {
		h := scSlots(t, nodes, slots...)
		h.Promote("orders", "site-b")
		scEvery(h, 3, 15, func() {
			t.Helper()
			scHeldUntil(h, "orders", "site-a", "site-b", 18)
			for l, node := range map[string]string{"active-standby": "a2", "standby-active": "b1", "standby-standby": "b2"} {
				scRoute(h, l, model.RouteStateHeld, "site-"+node[:1]+"/"+node)
				scNode(h, l, node)
			}
		})
		scEvery(h, 18, 21, func() {
			t.Helper()
			for _, l := range []string{"active-standby", "standby-active", "standby-standby"} {
				h.ExpectReset(l, model.RejectDRConflict)
			}
		})
	})
}

// SC35 for the standby slots, with two nodes at each site: site A is lost,
// orders is promoted at B at 22, and A returns with orders still active.
func TestIntegrationSC35StandbySlots(t *testing.T) {
	// returned plays the scenario until A reads Up beside B, declared at 42.
	returned := func(t *testing.T) *harness {
		t.Helper()
		h := scSlots(t, []string{"a1", "a2", "b1", "b2"}, "active/standby", "standby/active", "standby/standby")
		h.Down("a1")
		h.Down("a2")
		h.At(scSec(22))
		h.Promote("orders", "site-b")

		// servedAtB is B as the active site beside an A that is not Standby:
		// there is no standby site (R21 rule 2, R23 row 4).
		servedAtB := func() {
			t.Helper()
			scNode(h, "orders", "b1")
			scNode(h, "active-standby", "b2")
			scNoStandby(h, "standby-active")
			scNoStandby(h, "standby-standby")
		}
		h.At(scSec(24))
		scValues(h, "orders", "none", "up")
		servedAtB()

		h.At(scSec(30))
		h.VPN("a1", "orders", model.LocalStatusDown)
		h.Up("a1")
		h.Up("a2")
		h.At(scSec(33))
		scValues(h, "orders", "none", "up")
		servedAtB()
		h.At(scSec(36))
		scValues(h, "orders", "not-up", "up")
		servedAtB()

		h.At(scSec(40))
		h.VPN("a1", "orders", model.LocalStatusUp)
		h.At(scSec(42))
		return h
	}
	// held is one round of the conflict hold: B alone is the held picture.
	held := func(h *harness) {
		t.Helper()
		scHeldUntil(h, "orders", "site-b", "", 57)
		scRoute(h, "active-standby", model.RouteStateHeld, "site-b/b2")
		scNode(h, "active-standby", "b2")
		scNoStandby(h, "standby-active")
		scNoStandby(h, "standby-standby")
	}
	// settled is A as the standby site.
	settled := func(h *harness) {
		t.Helper()
		scResult(h, "orders", "resolved", "site-b", "site-a")
		scNode(h, "orders", "b1")
		scNode(h, "active-standby", "b2")
		scNode(h, "standby-active", "a1")
		scNode(h, "standby-standby", "a2")
	}
	listeners := []string{"orders", "active-standby", "standby-active", "standby-standby"}

	t.Run("refused at the deadline, until A is set to standby", func(t *testing.T) {
		h := returned(t)
		scEvery(h, 42, 54, func() { held(h) })
		scEvery(h, 57, 60, func() {
			t.Helper()
			for _, l := range listeners {
				h.ExpectReset(l, model.RejectDRConflict)
			}
		})
		h.Demote("orders", "site-a")
		h.At(scSec(63))
		settled(h)
	})

	t.Run("A set to standby inside the hold", func(t *testing.T) {
		h := returned(t)
		held(h)
		h.At(scSec(46))
		h.Demote("orders", "site-a")
		scEvery(h, 48, 60, func() { settled(h) })
		for _, l := range listeners {
			if n := h.Rejects(l)[model.RejectDRConflict]; n != 0 {
				t.Errorf("t=%v: %v resets of %s with dr-conflict, want none", h.T(), n, l)
			}
		}
	})
}

// A dr group of 2 + 1 nodes (SC52, design 5): a role selector with node:
// standby loads with a notice, is refused while its site is the one-node site,
// and resolves after the role has moved to the pair.
func TestIntegrationDRAsymmetricStandbyNodeSlots(t *testing.T) {
	h := scSlots(t, []string{"a1", "a2", "b1"}, "active/standby", "standby/standby")
	scLogged(h, "level=INFO", `msg="config notice"`, "listeners[1].target", "while it is the active site", "standby-unavailable")
	scLogged(h, "level=INFO", `msg="config notice"`, "listeners[2].target", "while it is the standby site", "standby-unavailable")

	scEvery(h, 0, 3, func() {
		t.Helper()
		scNode(h, "active-standby", "a2")
		scNoStandby(h, "standby-standby")
	})
	h.Switchover("orders", "site-a", "site-b")
	scEvery(h, 6, 9, func() {
		t.Helper()
		scNode(h, "orders", "b1")
		scNoStandby(h, "active-standby")
		scNode(h, "standby-standby", "a2")
	})
	h.Switchover("orders", "site-b", "site-a")
	h.At(scSec(12))
	scNode(h, "orders", "a1")
	scNode(h, "active-standby", "a2")
	scNoStandby(h, "standby-standby")
}

// A listener whose target names a site (design 5): the HA result of that site
// alone, with no VPN gate (R23 rows 5 to 8).
func TestIntegrationNamedSiteListener(t *testing.T) {
	nodes := []string{"a1", "a2", "b1", "b2"}
	h := startHarness(t, options{
		config: configYAML(model.ModeDR, nodes, []string{"orders"}, listenerYAML("orders", 0, "orders"),
			scRoleYAML("fixed", 1, "", "site-b/active"), scRoleYAML("fixed-standby", 2, "", "site-b/standby")),
		nodes: nodes,
	})
	h.Step()
	h.Zero()
	// B is the standby site of orders.
	scNode(h, "orders", "a1")
	scNode(h, "fixed", "b1")
	scNode(h, "fixed-standby", "b2")

	// orders is down at both sites: no route of the VPN, the site's routes
	// stay.
	h.VPN("a1", "orders", model.LocalStatusDown)
	h.VPN("b1", "orders", model.LocalStatusDown)
	h.At(scSec(3))
	h.ExpectReset("orders", model.RejectVPNNotUp)
	scNode(h, "fixed", "b1")
	scNode(h, "fixed-standby", "b2")

	// B's active node gives no answer from 3 on: held from 9 until 24, then
	// signal-lost. orders is up again at A and does not notice.
	h.VPN("a1", "orders", model.LocalStatusUp)
	h.SEMPDown("b1")
	scEvery(h, 9, 21, func() {
		t.Helper()
		h.ExpectSite("site-b", "held", "b1", "")
		scRoute(h, "fixed", model.RouteStateHeld, "site-b/b1")
		scRoute(h, "fixed-standby", model.RouteStateHeld, "site-b/b2")
		scNode(h, "fixed", "b1")
		scNode(h, "orders", "a1")
	})
	h.At(scSec(24))
	h.ExpectReset("fixed", model.RejectSignalLost)
	h.ExpectReset("fixed-standby", model.RejectSignalLost)
	scNode(h, "orders", "a1")
}

// An sni block with a route and a default that name a site, beside a route by
// VPN (design 5, 6.3): each follows the HA pair of its own site, whatever the
// VPNs read and whatever happens at the other site.
func TestIntegrationNamedSiteBehindSNI(t *testing.T) {
	const orders, fixed, unknown = "orders.example.test", "site-a.example.test", "other.example.test"
	listener := "  - name: tls\n    bind: \"127.0.0.1:55443\"\n    protocol: tcps\n    backend_port: " + backendPortMark + "\n    sni:\n" +
		"      unknown_sni: default\n      default: site-b\n" +
		"      routes:\n" +
		"        - { host: " + orders + ", vpn: orders }\n" +
		"        - { host: " + fixed + ", target: { site: site-a } }\n"
	roots := x509.NewCertPool()
	sni := &ftSNILog{names: map[string][]string{}}
	nodes := []string{"a1", "a2", "b1", "b2"}
	h := startHarness(t, options{
		config: configYAML(model.ModeDR, nodes, []string{"orders"}, listener),
		nodes:  nodes,
		// A node of A cannot serve the default route's client, nor the reverse.
		backendTLS: map[string]*tls.Config{
			"a1": sni.backend(t, "a1", roots, orders, fixed),
			"a2": sni.backend(t, "a2", roots, orders, fixed),
			"b1": sni.backend(t, "b1", roots, unknown),
			"b2": sni.backend(t, "b2", roots, unknown),
		},
	})
	h.Step()
	h.Zero()
	reset := func(name string, reason model.RejectReason) {
		t.Helper()
		before := h.Rejects("tls")
		_, err := ftTLS(h, "tls", name, roots)
		ftExpectOneReject(h, "tls", before, reason, err)
	}
	ftExpectTLSNode(h, "tls", orders, "a1", roots)
	ftExpectTLSNode(h, "tls", fixed, "a1", roots)
	// B is the standby site of orders, and its node is reached all the same.
	ftExpectTLSNode(h, "tls", unknown, "b1", roots)

	// orders is shut down at A.
	h.VPN("a1", "orders", model.LocalStatusDown)
	h.At(scSec(3))
	reset(orders, model.RejectVPNNotUp)
	ftExpectTLSNode(h, "tls", fixed, "a1", roots)
	ftExpectTLSNode(h, "tls", unknown, "b1", roots)

	// A's pair fails over after the round at 3; b1 releases activity and b2
	// does not take over.
	h.Failover("a1", "a2")
	h.Standby("b1")
	h.At(scSec(9))
	h.ExpectSite("site-a", "resolved", "a2", "")
	h.ExpectSite("site-b", "unresolved", "", "none-active")
	ftExpectTLSNode(h, "tls", fixed, "a2", roots)
	reset(unknown, model.RejectNoneActive)
}

// A pinned VPN (R22) with a slot for each node of its site: the other site's
// value is read and shown and routes nothing, and a reload that asks for a
// slot which the pinned site can never provide is rejected and changes nothing
// (E30).
func TestIntegrationPinnedVPNSlots(t *testing.T) {
	nodes := []string{"a1", "a2", "b1"}
	text := strings.Replace(configYAML(model.ModeDR, nodes, []string{"audit"}, listenerYAML("audit", 0, "audit"),
		scRoleYAML("audit-standby", 1, "audit", "active/standby")), "  - name: audit\n", "  - name: audit\n    pinned_site: site-a\n", 1)
	h := startHarness(t, options{config: text, nodes: nodes, before: func(h *harness) {
		h.VPN("b1", "audit", model.LocalStatusUp)
	}})
	h.Step()
	h.Zero()

	// Up at both sites is no conflict, and B's value makes no standby site.
	served := func(b string) {
		t.Helper()
		scValues(h, "audit", "up", b)
		scResult(h, "audit", "resolved", "site-a", "")
		scNode(h, "audit", "a1")
		scNode(h, "audit-standby", "a2")
	}
	served("up")
	h.VPN("b1", "audit", model.LocalStatusStandby)
	h.At(scSec(3))
	served("standby")

	// Down at A: refused at once, although B reads Up.
	h.VPN("a1", "audit", model.LocalStatusDown)
	h.VPN("b1", "audit", model.LocalStatusUp)
	h.At(scSec(6))
	scValues(h, "audit", "not-up", "up")
	h.ExpectReset("audit", model.RejectVPNNotUp)
	h.ExpectReset("audit-standby", model.RejectVPNNotUp)
	h.VPN("a1", "audit", model.LocalStatusUp)
	h.At(scSec(9))
	served("up")
	scNotLogged(h, `msg="conflict declared"`)

	for _, tc := range []struct{ old, repl, says string }{
		{"site: active, node: standby", "site: standby, node: active", "is pinned to site site-a, which has no standby site"},
		{"pinned_site: site-a", "pinned_site: site-b", "is pinned to site site-b, which has one node"},
	} {
		if h.Reload(strings.Replace(text, tc.old, tc.repl, 1)) {
			h.fail("t=%v: the reload with %q was accepted", h.T(), tc.repl)
		}
		scLogged(h, "level=ERROR", "reload rejected", tc.says)
		served("up")
	}
}
