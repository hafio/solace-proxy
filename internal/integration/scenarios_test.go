package integration

// The scenario half of the integration suite (WO-15): one end-to-end test per
// scenario of docs/plan/scenarios.md, named after its id. The HA scenarios and
// the helpers of the scenarios are here, the DR ones in scenarios_dr_test.go.
//
// t = 0 is the event, taken just after a round (scenarios.md 3.7). A fake
// backend on loopback cannot leave a TCP connect unanswered, so a "dial fails"
// of a dead host is a refused dial here: the same dial-failed reset, without
// the dial_timeout stall.

import (
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

// scSec is a scenario time in seconds.
func scSec(n int) time.Duration { return time.Duration(n) * time.Second }

// scEvery runs f at every tick from one scenario time to another, both in
// seconds and both included.
func scEvery(h *harness, from, to int, f func()) {
	h.t.Helper()
	for s := from; s <= to; s += 3 {
		h.At(scSec(s))
		f()
	}
}

// scOpenTick advances to the next tick and leaves its round open, so that a
// client can connect at the tick before the round is published (R24). It needs
// a node that hangs: without one the round is published at once. The returned
// func waits for the round.
func scOpenTick(h *harness) (publish func()) {
	h.t.Helper()
	if len(h.inflight) == 0 {
		h.fail("t=%v: a round stays open only while a node hangs", h.T())
	}
	tick := h.lastTick.Add(h.cfg.Probes.Interval)
	before := h.beforeTick(tick)
	h.clock.Advance(tick.Sub(h.clock.Now()))
	h.lastTick = tick
	return func() {
		h.t.Helper()
		h.awaitRound(tick, before)
	}
}

// scRoute checks the outcome of a listener's route in /status: "dial" or
// "held" with the node as site/name, or a refusal state with no node.
func scRoute(h *harness, listener string, state model.RouteState, node string) {
	h.t.Helper()
	for _, l := range h.Status().Listeners {
		if l.Name != listener || len(l.Routes) != 1 {
			continue
		}
		o := l.Routes[0].Outcome
		if o.State != string(state) || o.Node != node {
			h.t.Errorf("t=%v: the route of %s is %s node %q reason %q, want %s node %q", h.T(), listener, o.State, o.Node, o.Reason, state, node)
		}
		return
	}
	h.fail("t=%v: /status has no listener %s with one route", h.T(), listener)
}

// scNode connects, requires the node and closes the connection again.
func scNode(h *harness, listener, node string) {
	h.t.Helper()
	h.ExpectNode(listener, node).Close()
}

// scDialFails is "-> node, dial fails": the route names the node, and a
// connection is reset with dial-failed.
func scDialFails(h *harness, listener string, state model.RouteState, node string) {
	h.t.Helper()
	scRoute(h, listener, state, node)
	h.ExpectReset(listener, model.RejectDialFailed)
}

// scNoRejects requires that no connection of the listener was ever reset.
func scNoRejects(h *harness, listener string) {
	h.t.Helper()
	for reason, n := range h.Rejects(listener) {
		if n != 0 {
			h.t.Errorf("t=%v: %v connections to %s were reset with %s, want none", h.T(), n, listener, reason)
		}
	}
}

// scLogged requires a log line with every part.
func scLogged(h *harness, parts ...string) {
	h.t.Helper()
	if len(h.logs.Lines(parts...)) == 0 {
		h.t.Errorf("t=%v: no log line holds all of %q\nlog:\n%s", h.T(), parts, h.logs.String())
	}
}

// scNotLogged requires that no log line has every part.
func scNotLogged(h *harness, parts ...string) {
	h.t.Helper()
	if lines := h.logs.Lines(parts...); len(lines) != 0 {
		h.t.Errorf("t=%v: want no log line with %q, got:\n%s", h.T(), parts, strings.Join(lines, "\n"))
	}
}

// scRefuseDials makes the node's backend refuse new dials and leaves the open
// connections as they are: what a client of a dead host sees of the proxy.
func scRefuseDials(h *harness, name string) {
	h.t.Helper()
	if err := h.node(name).backendRaw.Close(); err != nil {
		h.t.Fatalf("close the backend listener of %s: %v", name, err)
	}
}

// scHA starts an ha group with the listener smf, warmed up, with a1 active at
// t = 0.
func scHA(t *testing.T) *harness {
	t.Helper()
	nodes := []string{"a1", "a2"}
	h := startHarness(t, options{
		config: configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, "")),
		nodes:  nodes,
	})
	h.Step()
	h.Zero()
	h.ExpectSite("site-a", "resolved", "a1", "")
	return h
}

// scSiteHeldUntil checks a conflict-held site: the held node, the cause and
// the deadline, in scenario seconds.
func scSiteHeldUntil(h *harness, site, node string, until int) {
	h.t.Helper()
	s := h.Site(site)
	if s.Result != "held" || s.State != string(model.SiteStateConflictHeld) || s.ResolvedNode != node ||
		s.Hold == nil || s.Hold.Cause != string(model.ReasonHAConflict) {
		h.t.Errorf("t=%v: %s is %s state %q node %q hold %+v, want the conflict hold of %s",
			h.T(), site, s.Result, s.State, s.ResolvedNode, s.Hold, node)
		return
	}
	got, err := time.Parse(time.RFC3339Nano, s.Hold.Until)
	if err != nil || !got.Equal(h.zero.Add(scSec(until))) {
		h.t.Errorf("t=%v: %s is held until %q, want t=%v", h.T(), site, s.Hold.Until, scSec(until))
	}
}

// scTargetChanges is target_changes of a listener's one route in /status.
func scTargetChanges(h *harness, listener string) uint64 {
	h.t.Helper()
	for _, l := range h.Status().Listeners {
		if l.Name == listener && len(l.Routes) == 1 {
			return l.Routes[0].Counters.TargetChanges
		}
	}
	h.fail("t=%v: /status has no listener %s with one route", h.T(), listener)
	return 0
}

// SC4, controlled failover: the operator releases activity on a1 at 0, a2
// takes over at T = 4 s; and a takeover before the first round after the
// release. The fake backend of a1 accepts where a real standby rejects.
func TestIntegrationSC4(t *testing.T) {
	t.Run("a2 takes over at 4", func(t *testing.T) {
		h := scHA(t)
		established := h.ExpectNode("smf", "a1")

		// Row 0: release; -> a1.
		h.Standby("a1")
		scNode(h, "smf", "a1")

		// Row 3: a1 ACTIVE*, Resolved(a1): -> a1.
		h.At(scSec(3))
		h.ExpectVerdict("a1", "active", true)
		h.ExpectVerdict("a2", "not-active", false)
		h.ExpectSite("site-a", "resolved", "a1", "")
		scRoute(h, "smf", model.RouteStateDial, "site-a/a1")
		scNode(h, "smf", "a1")

		h.At(scSec(4))
		h.Active("a2")

		// Row 6: a2 has one A of two, Unresolved(none-active).
		h.At(scSec(6))
		h.ExpectVerdict("a1", "not-active", false)
		h.ExpectVerdict("a2", "not-active", false)
		h.ExpectSite("site-a", "unresolved", "", "none-active")
		h.ExpectReset("smf", model.RejectNoneActive)

		// Row 9 and after: Resolved(a2): -> a2.
		scEvery(h, 9, 12, func() {
			t.Helper()
			h.ExpectVerdict("a2", "active", false)
			h.ExpectSite("site-a", "resolved", "a2", "")
			if s := h.Site("site-a").StandbyNode; s != "a1" {
				t.Errorf("t=%v: site-a has standby node %q, want a1", h.T(), s)
			}
			scNode(h, "smf", "a2")
		})
		for reason, n := range h.Rejects("smf") {
			if reason != model.RejectNoneActive && n != 0 {
				t.Errorf("t=%v: %v resets with %s, want none but none-active", h.T(), n, reason)
			}
		}
		scNotLogged(h, `msg="hold started"`)
		established.ExpectRelays()
	})

	// Then a2 is confirmed in the round in which a1 leaves: nothing refused.
	t.Run("takeover before the first round", func(t *testing.T) {
		h := scHA(t)
		established := h.ExpectNode("smf", "a1")
		h.Standby("a1")
		h.Active("a2")

		h.At(scSec(3))
		h.ExpectSite("site-a", "resolved", "a1", "")
		scNode(h, "smf", "a1")
		scEvery(h, 6, 9, func() {
			t.Helper()
			h.ExpectVerdict("a1", "not-active", false)
			h.ExpectVerdict("a2", "active", false)
			h.ExpectSite("site-a", "resolved", "a2", "")
			scNode(h, "smf", "a2")
		})
		scNoRejects(h, "smf")
		established.ExpectRelays()
	})
}

// SC6, the active node crashes and its host gives no TCP answer; a2 takes over
// at K. The second half of the text: the host is up and only the broker
// process is dead.
func TestIntegrationSC6(t *testing.T) {
	// K is the takeover; before the hold ends, and after it (TM10).
	for _, tc := range []struct {
		name   string
		silent bool // the host answers nothing: SEMP requests run into their timeout
		k      int
	}{
		{"silent host, a2 takes over inside the hold", true, 9},
		{"silent host, a2 takes over after the hold", true, 24},
		{"broker process dead, a2 takes over inside the hold", false, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := scHA(t)
			established := h.ExpectNode("smf", "a1")
			changes := scTargetChanges(h, "smf")

			// t = 0: a1 crashes.
			if tc.silent {
				h.Hang("a1")
				scRefuseDials(h, "a1")
			} else {
				h.Down("a1")
			}

			// Row 3: a1 -- (pending) : ACTIVE, or a suspect when SEMP refuses
			// at once: -> a1, dial fails.
			h.At(scSec(3))
			h.ExpectVerdict("a1", "active", !tc.silent)
			h.ExpectVerdict("a2", "not-active", false)
			h.ExpectSite("site-a", "resolved", "a1", "")
			scDialFails(h, "smf", model.RouteStateDial, "site-a/a1")

			// Row 6 until 21: a1 UNKNOWN, Held(a1, until 21): dial fails.
			held := func() {
				t.Helper()
				h.ExpectVerdict("a1", "unknown", false)
				h.ExpectSite("site-a", "held", "a1", "")
				scDialFails(h, "smf", model.RouteStateHeld, "site-a/a1")
			}
			k := scSec(tc.k)
			scEvery(h, 6, min(tc.k, 18), held)

			// Row 21, when a2 has not taken over: signal-lost, in force from
			// the deadline itself (R24).
			if tc.k > 21 {
				if tc.silent {
					publish := scOpenTick(h)
					h.ExpectReset("smf", model.RejectSignalLost)
					publish()
				}
				scEvery(h, 21, tc.k, func() {
					t.Helper()
					h.ExpectSite("site-a", "unresolved", "", "signal-lost")
					h.ExpectReset("smf", model.RejectSignalLost)
				})
			}

			// t = K: a2 takes over.
			h.At(k)
			h.Active("a2")

			// Row K + 3: a2 has one A of two: as the row before.
			h.At(k + scSec(3))
			h.ExpectVerdict("a2", "not-active", false)
			if tc.k > 21 {
				h.ExpectSite("site-a", "unresolved", "", "signal-lost")
				h.ExpectReset("smf", model.RejectSignalLost)
			} else {
				held()
			}

			// Row K + 6: a2 ACTIVE, Resolved(a2): -> a2. With K inside the
			// hold there is no signal-lost row.
			h.At(k + scSec(6))
			h.ExpectVerdict("a2", "active", false)
			h.ExpectSite("site-a", "resolved", "a2", "")
			scNode(h, "smf", "a2")
			if tc.k < 18 {
				if n := h.Rejects("smf")[model.RejectSignalLost]; n != 0 {
					t.Errorf("t=%v: %v resets with signal-lost, want none when a2 is confirmed inside the hold", h.T(), n)
				}
			}
			scLogged(h, `msg="hold started"`, "node=a1")
			// Operator: every dial-failed reset is one failed dial, and the
			// target changes from a1 to a2, over no target after the hold.
			dials := h.Metrics()[`solace_proxy_dial_errors_total{listener="smf",reason="refused"}`]
			if failed := h.Rejects("smf")[model.RejectDialFailed]; dials != failed {
				t.Errorf("t=%v: %v refused dials counted, want %v as the dial-failed resets", h.T(), dials, failed)
			}
			want := uint64(1)
			if tc.k > 21 {
				want = 2
			}
			if got := scTargetChanges(h, "smf") - changes; got != want {
				t.Errorf("t=%v: the target changed %d times, want %d", h.T(), got, want)
			}
			// The proxy closes nothing (R25); the dead host's connections are
			// for keepalive to close.
			if tc.silent {
				established.ExpectRelays()
			}
		})
	}
}

// SC15, SEMP down on the active node only, the broker healthy: held, then
// signal-lost from 21 until SEMP is back and a1 is confirmed again.
func TestIntegrationSC15(t *testing.T) {
	// SEMP back at E: no refusal up to 15; the hold ends at 21 either way, and
	// after that a1 is served 3 to 6 s after E. With E in 15 to 18 the second A
	// falls in the round at 21: refused from 21 until that round is published.
	for _, tc := range []struct {
		name     string
		back     int  // E
		served   int  // the tick at which a1 is confirmed again
		refusals bool // a connection was refused on the way
	}{
		{"back at 12", 12, 18, false},
		{"back at 16", 16, 21, true},
		{"back at 19", 19, 24, true},
		{"back at 25", 25, 30, true},
	} {
		t.Run("connect refused, SEMP "+tc.name, func(t *testing.T) {
			h := scHA(t)
			established := h.ExpectNode("smf", "a1")

			h.SEMPDown("a1")

			// Row 3: -- (a failure at once) : ACTIVE*: -> a1.
			h.At(scSec(3))
			h.ExpectVerdict("a1", "active", true)
			h.ExpectVerdict("a2", "not-active", false)
			scRoute(h, "smf", model.RouteStateDial, "site-a/a1")
			scNode(h, "smf", "a1")
			scLogged(h, "level=WARN", `msg="semp probe failed"`, "node=a1", "probe=redundancy", "class=connect")

			rows := func(to int) {
				t.Helper()
				for s := int(h.T()/time.Second)/3*3 + 3; s <= to; s += 3 {
					h.At(scSec(s))
					switch {
					case s >= tc.served:
						h.ExpectSite("site-a", "resolved", "a1", "")
						scNode(h, "smf", "a1")
					case s < 21: // Row 6: Held(a1, until 21).
						h.ExpectSite("site-a", "held", "a1", "")
						scRoute(h, "smf", model.RouteStateHeld, "site-a/a1")
						scNode(h, "smf", "a1")
					default: // Row 21: Unresolved(signal-lost).
						h.ExpectSite("site-a", "unresolved", "", "signal-lost")
						h.ExpectReset("smf", model.RejectSignalLost)
					}
				}
			}
			rows(tc.back)
			h.At(scSec(tc.back))
			h.SEMPUp("a1")
			if tc.back == 16 {
				h.Hang("a2") // keeps the round at 21 open
				rows(18)     // the first A of two: still held
				publish := scOpenTick(h)
				h.ExpectReset("smf", model.RejectSignalLost)
				publish()
				h.ExpectSite("site-a", "resolved", "a1", "")
				scNode(h, "smf", "a1")
			}
			rows(tc.served + 3)

			h.ExpectVerdict("a1", "active", false)
			if got := h.Rejects("smf")[model.RejectSignalLost] > 0; got != tc.refusals {
				t.Errorf("t=%v: refusals seen %v, want %v with SEMP back at %d", h.T(), got, tc.refusals, tc.back)
			}
			established.ExpectRelays()
		})
	}

	// A port that drops packets: pending at 3 with the latest A kept, then the
	// timeout: same verdict times and routes.
	t.Run("port drops packets", func(t *testing.T) {
		h := scHA(t)
		established := h.ExpectNode("smf", "a1")
		h.Hang("a1")

		h.At(scSec(3))
		h.ExpectVerdict("a1", "active", false)
		scNode(h, "smf", "a1")
		scEvery(h, 6, 18, func() {
			t.Helper()
			h.ExpectVerdict("a1", "unknown", false)
			h.ExpectSite("site-a", "held", "a1", "")
			scRoute(h, "smf", model.RouteStateHeld, "site-a/a1")
			scNode(h, "smf", "a1")
		})
		publish := scOpenTick(h) // 21: the deadline itself (R24)
		h.ExpectReset("smf", model.RejectSignalLost)
		publish()
		h.ExpectSite("site-a", "unresolved", "", "signal-lost")
		h.ExpectReset("smf", model.RejectSignalLost)

		h.At(scSec(27))
		h.Answer("a1")
		h.At(scSec(30))
		h.ExpectReset("smf", model.RejectSignalLost)
		h.At(scSec(33))
		h.ExpectSite("site-a", "resolved", "a1", "")
		scNode(h, "smf", "a1")
		established.ExpectRelays()
	})

	// SEMP down on the standby a2 only: a2 UNKNOWN, the default route is
	// unaffected, the site has no standby node.
	t.Run("standby only", func(t *testing.T) {
		h := scHA(t)
		h.SEMPDown("a2")
		scEvery(h, 3, 24, func() {
			t.Helper()
			h.ExpectSite("site-a", "resolved", "a1", "")
			scNode(h, "smf", "a1")
			if h.T() < scSec(6) {
				return
			}
			h.ExpectVerdict("a2", "unknown", false)
			if s := h.Site("site-a").StandbyNode; s != "" {
				t.Errorf("t=%v: site-a has standby node %q, want none", h.T(), s)
			}
		})
		scNoRejects(h, "smf")
	})

	// dr mode, the VPN list without an answer in the round of the last A: the
	// VPN route ends one interval before the hold, 18 s after that A's event
	// (R29, SC41).
	t.Run("dr, no VPN list in the round of the last A", func(t *testing.T) {
		h := scDR(t, []string{"a1", "b1"})
		h.Update("a1", func(s *fakebroker.Script) {
			s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, ExecuteCode: "fail"}
		})
		h.At(scSec(3)) // the last A of a1
		h.SEMPDown("a1")
		scEvery(h, 6, 18, func() {
			t.Helper()
			scNode(h, "orders", "a1")
		})
		scEvery(h, 21, 21, func() {
			t.Helper()
			h.ExpectSite("site-a", "held", "a1", "")
			h.ExpectReset("orders", model.RejectSignalLost)
		})
	})
}

// SC16, SEMP down on both nodes and no broker event: as SC15 for a1, with a2
// also UNKNOWN.
func TestIntegrationSC16(t *testing.T) {
	for _, tc := range []struct {
		name         string
		back, served int
	}{
		// Between 15 and 21: as SC15, which shows the refusal from 21 until
		// the round at 21 is published.
		{"SEMP back at 16", 16, 21},
		{"SEMP back at 24", 24, 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := scHA(t)
			established := h.ExpectNode("smf", "a1")
			h.SEMPDown("a1")
			h.SEMPDown("a2")

			h.At(scSec(3))
			h.ExpectVerdict("a1", "active", true)
			scNode(h, "smf", "a1")
			// Operator: ERROR semp-outage (R18) with the failure classes.
			scLogged(h, "level=ERROR", "msg=semp-outage", "site-a/a1=connect", "site-a/a2=connect")

			rows := func(from, to int) {
				t.Helper()
				scEvery(h, from, to, func() {
					t.Helper()
					switch s := int(h.T() / time.Second); {
					case s >= tc.served:
						h.ExpectSite("site-a", "resolved", "a1", "")
						scNode(h, "smf", "a1")
					case s < 21:
						h.ExpectSite("site-a", "held", "a1", "")
						scRoute(h, "smf", model.RouteStateHeld, "site-a/a1")
						scNode(h, "smf", "a1")
					default:
						h.ExpectSite("site-a", "unresolved", "", "signal-lost")
						h.ExpectReset("smf", model.RejectSignalLost)
					}
				})
			}
			rows(6, tc.back/3*3)
			if n := len(h.logs.Lines("msg=semp-outage")); n != 1 {
				t.Errorf("t=%v: %d semp-outage lines, want 1", h.T(), n)
			}
			h.ExpectVerdict("a1", "unknown", false)
			h.ExpectVerdict("a2", "unknown", false)

			h.At(scSec(tc.back))
			h.SEMPUp("a1")
			h.SEMPUp("a2")
			rows(tc.back/3*3+3, tc.served+3)
			h.ExpectVerdict("a2", "not-active", false)
			established.ExpectRelays()
		})
	}

	// dr mode: the VPN routes end at 15 to 18 s when the VPN list had no answer
	// in the round of the last A (R29, SC43).
	t.Run("dr, no VPN list in the round of the last A", func(t *testing.T) {
		h := scDR(t, []string{"a1", "b1"})
		for _, n := range []string{"a1", "b1"} {
			h.Update(n, func(s *fakebroker.Script) {
				s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, ExecuteCode: "fail"}
			})
		}
		h.At(scSec(3))
		h.SEMPDown("a1")
		h.SEMPDown("b1")
		scEvery(h, 6, 18, func() {
			t.Helper()
			scNode(h, "orders", "a1")
		})
		scEvery(h, 21, 24, func() {
			t.Helper()
			h.ExpectReset("orders", model.RejectSignalLost)
		})
	})
}

// SC63, the HA half: a failover in which both nodes read Local Active for a
// moment. a2 is confirmed while a1 still answers A, a1 is held; a1 reports N
// inside the hold and the site resolves to a2 at once. Nothing is refused.
func scOverlapHA(t *testing.T) {
	h := scHA(t)
	established := h.ExpectNode("smf", "a1")

	h.Active("a2")
	h.At(scSec(3))
	h.ExpectSite("site-a", "resolved", "a1", "")
	scNode(h, "smf", "a1")

	// Both ACTIVE: the conflict hold, Held(a1, until 21).
	scEvery(h, 6, 9, func() {
		t.Helper()
		h.ExpectVerdict("a1", "active", false)
		h.ExpectVerdict("a2", "active", false)
		scSiteHeldUntil(h, "site-a", "a1", 21)
		scRoute(h, "smf", model.RouteStateHeld, "site-a/a1")
		scNode(h, "smf", "a1")
	})
	scLogged(h, "level=ERROR", `msg="conflict declared"`, "site=site-a", "held=a1")
	h.At(scSec(10))
	h.Standby("a1")
	scNode(h, "smf", "a1")

	// a1 reads N: Resolved(a2) at once (R13 rule 2), past the deadline too.
	// The episode closes when no round has seen the conflict since 9 for the
	// hold.
	scEvery(h, 12, 27, func() {
		t.Helper()
		h.ExpectSite("site-a", "resolved", "a2", "")
		scNode(h, "smf", "a2")
		if h.T() < scSec(24) {
			scNotLogged(h, `msg="conflict episode closed"`)
		} else {
			scLogged(h, `msg="conflict episode closed"`)
		}
	})
	scNoRejects(h, "smf")
	established.ExpectRelays()
}
