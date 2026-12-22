package integration

// The DR scenarios of the integration suite (WO-15) and the dr groups with one
// node per site and with 2 + 1 nodes. The helpers are in scenarios_test.go.

import (
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

// scDRConfig is a dr group with one listener per VPN, named after it.
func scDRConfig(nodes []string, vpns ...string) string {
	listeners := make([]string, 0, len(vpns))
	for i, v := range vpns {
		listeners = append(listeners, listenerYAML(v, i, v))
	}
	return configYAML(model.ModeDR, nodes, vpns, listeners...)
}

// scStartDR starts a dr group, warmed up, with t = 0 at the newest round.
// before may be nil.
func scStartDR(t *testing.T, nodes, vpns []string, before func(*harness)) *harness {
	t.Helper()
	h := startHarness(t, options{config: scDRConfig(nodes, vpns...), nodes: nodes, before: before})
	h.Step()
	h.Zero()
	return h
}

// scDR is scStartDR with the VPN orders, active at site A.
func scDR(t *testing.T, nodes []string) *harness {
	t.Helper()
	h := scStartDR(t, nodes, []string{"orders"}, nil)
	scResult(h, "orders", "resolved", "site-a", "site-b")
	return h
}

// scAuditAtB makes audit replication-active at site B (scenarios.md 4.2).
func scAuditAtB(h *harness) {
	h.VPN("a1", "audit", model.LocalStatusStandby)
	h.VPN("b1", "audit", model.LocalStatusUp)
}

// scResult checks the VPN result of /status: the state, the active and the
// standby site.
func scResult(h *harness, vpn, state, active, standby string) {
	h.t.Helper()
	r := h.VPNStatus(vpn).Result
	if r.State != state || r.ActiveSite != active || r.StandbySite != standby {
		h.t.Errorf("t=%v: %s is %s active %q standby %q, want %s active %q standby %q",
			h.T(), vpn, r.State, r.ActiveSite, r.StandbySite, state, active, standby)
	}
}

// scValues checks the values of a VPN at site A and site B: up, standby,
// not-up or none.
func scValues(h *harness, vpn, a, b string) {
	h.t.Helper()
	got := map[string]string{}
	for _, v := range h.VPNStatus(vpn).Values {
		got[v.Site] = v.Value
	}
	if got["site-a"] != a || got["site-b"] != b {
		h.t.Errorf("t=%v: %s reads %q / %q, want %q / %q", h.T(), vpn, got["site-a"], got["site-b"], a, b)
	}
}

// scHeldUntil checks a conflict-held VPN result: the held active and standby
// site and the deadline, in scenario seconds.
func scHeldUntil(h *harness, vpn, active, standby string, until int) {
	h.t.Helper()
	scResult(h, vpn, "conflict-held", active, standby)
	r := h.VPNStatus(vpn).Result
	got, err := time.Parse(time.RFC3339Nano, r.Deadline)
	if want := h.zero.Add(scSec(until)); !r.ConflictHeld || err != nil || !got.Equal(want) {
		h.t.Errorf("t=%v: %s is held %v until %q, want held until t=%v", h.T(), vpn, r.ConflictHeld, r.Deadline, scSec(until))
	}
}

// SC32, controlled switchover of one VPN: orders set to standby at A, then
// active at B at P. audit, active at B, is not touched.
func TestIntegrationSC32(t *testing.T) {
	// B reads Up at once, or first Standby or Down while it activates (U10).
	for _, tc := range []struct {
		name string
		down bool
	}{
		{"B reads Up at once", false},
		{"B reads Down first", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := scStartDR(t, []string{"a1", "b1"}, []string{"orders", "audit"}, scAuditAtB)
			// Row "before": Up / Standby, site A: -> a1.
			scValues(h, "orders", "up", "standby")
			scResult(h, "orders", "resolved", "site-a", "site-b")
			established := h.ExpectNode("orders", "a1")

			// Row 0: A set to standby.
			h.Demote("orders", "site-a")

			// Row 3: Standby / Standby, none-active: reset at once.
			scEvery(h, 3, 9, func() {
				t.Helper()
				scValues(h, "orders", "standby", "standby")
				h.ExpectReset("orders", model.RejectNoneActive)
				scNode(h, "audit", "b1")
			})

			// Row P: B set to active, P = 10.
			h.At(scSec(10))
			first := 12
			if tc.down {
				h.VPN("b1", "orders", model.LocalStatusDown)
				h.At(scSec(12))
				h.ExpectReset("orders", model.RejectVPNNotUp)
				h.At(scSec(13))
				first = 15
			}
			h.Promote("orders", "site-b")

			// Row P + 3: -> b1 from B's first Up round.
			scEvery(h, first, first+6, func() {
				t.Helper()
				scValues(h, "orders", "standby", "up")
				scResult(h, "orders", "resolved", "site-b", "site-a")
				scNode(h, "orders", "b1")
				scNode(h, "audit", "b1")
			})
			established.ExpectRelays()
		})
	}
}

// SC34, the active site is lost, nobody promotes yet; then the operator
// promotes B at P.
func TestIntegrationSC34(t *testing.T) {
	// lost starts the group and makes a1 die at t = 0, with rows 3 and 6.
	lost := func(t *testing.T) (*harness, *client) {
		t.Helper()
		h := scDR(t, []string{"a1", "b1"})
		established := h.ExpectNode("orders", "a1")
		h.Hang("a1")
		scRefuseDials(h, "a1")
		return h, established
	}
	// rows are the ticks before B's Up is seen: row 3, then rows 6 and after.
	rows := func(h *harness, to int) {
		t.Helper()
		scEvery(h, 3, to, func() {
			t.Helper()
			scValues(h, "orders", "up", "standby")
			scResult(h, "orders", "resolved", "site-a", "site-b")
			if h.T() < scSec(6) {
				h.ExpectVerdict("a1", "active", false)
				h.ExpectVerdict("b1", "active", false)
				scDialFails(h, "orders", model.RouteStateDial, "site-a/a1")
				return
			}
			h.ExpectVerdict("a1", "unknown", false)
			h.ExpectSite("site-a", "held", "a1", "")
			scDialFails(h, "orders", model.RouteStateHeld, "site-a/a1")
		})
	}
	// served is the end of the table: -> b1.
	served := func(h *harness, from int) {
		t.Helper()
		scEvery(h, from, from+6, func() {
			t.Helper()
			scValues(h, "orders", "none", "up")
			scResult(h, "orders", "resolved", "site-b", "")
			scNode(h, "orders", "b1")
		})
	}

	t.Run("promotion after 21", func(t *testing.T) {
		h, established := lost(t)
		rows(h, 18)
		// Row 21: a1's readings end, signal-lost, from the deadline itself.
		publish := scOpenTick(h)
		h.ExpectReset("orders", model.RejectSignalLost)
		publish()
		scEvery(h, 21, 24, func() {
			t.Helper()
			h.ExpectSite("site-a", "unresolved", "", "signal-lost")
			scValues(h, "orders", "none", "standby")
			h.ExpectReset("orders", model.RejectSignalLost)
		})
		// Row P: -> b1 from the round after P.
		h.Promote("orders", "site-b")
		served(h, 27)
		established.ExpectRelays()
	})

	// P = 10: the conflict is declared at 12, site A is held until 27, and a1's
	// own hold ends at 21 first.
	t.Run("promotion at 10, while a1 is held", func(t *testing.T) {
		h, established := lost(t)
		rows(h, 9)
		h.At(scSec(10))
		h.Promote("orders", "site-b")
		scEvery(h, 12, 18, func() {
			t.Helper()
			scValues(h, "orders", "up", "up")
			scHeldUntil(h, "orders", "site-a", "site-b", 27)
			scDialFails(h, "orders", model.RouteStateHeld, "site-a/a1")
		})
		scLogged(h, "level=ERROR", `msg="conflict declared"`, "vpn=orders", "held=site-a")
		publish := scOpenTick(h) // 21: before the round is published
		h.ExpectReset("orders", model.RejectSignalLost)
		publish()
		h.ExpectSite("site-a", "unresolved", "", "signal-lost")
		served(h, 21)
		if n := h.Rejects("orders")[model.RejectDRConflict]; n != 0 {
			t.Errorf("t=%v: %v resets with dr-conflict, want none: the conflict deadline is after a1's end", h.T(), n)
		}
		established.ExpectRelays()
	})

	// P = 4: B's Up is seen at 6, the deadline is 21 as a1's end is: a tie
	// gives the conflict reason (R24).
	t.Run("conflict deadline at 21, a tie", func(t *testing.T) {
		h, established := lost(t)
		rows(h, 3)
		h.At(scSec(4))
		h.Promote("orders", "site-b")
		scEvery(h, 6, 18, func() {
			t.Helper()
			scHeldUntil(h, "orders", "site-a", "site-b", 21)
			scDialFails(h, "orders", model.RouteStateHeld, "site-a/a1")
		})
		publish := scOpenTick(h)
		h.ExpectReset("orders", model.RejectDRConflict)
		publish()
		served(h, 21)
		established.ExpectRelays()
	})
}

// SC35, the failed site returns still active after SC34's promotion: a1 boots
// with orders configured active while b1 serves it.
func TestIntegrationSC35(t *testing.T) {
	// lost starts the group, loses a1 at t = 0 and promotes B at p.
	lost := func(t *testing.T, p int) *harness {
		t.Helper()
		h := scDR(t, []string{"a1", "b1"})
		h.Down("a1")
		h.At(scSec(p))
		h.Promote("orders", "site-b")
		return h
	}
	// boot brings a1 up just after the round at "at", with status for orders,
	// and checks row 1: one A of two, no value at A: -> b1.
	boot := func(h *harness, at int, status model.LocalStatus) {
		t.Helper()
		h.At(scSec(at))
		h.VPN("a1", "orders", status)
		h.Up("a1")
		h.At(scSec(at + 3))
		h.ExpectVerdict("a1", "unknown", false)
		scValues(h, "orders", "none", "up")
		scNode(h, "orders", "b1")
	}
	// held is row 3 and 4: conflict at "declared", site B held 15 s.
	held := func(h *harness, declared int) {
		t.Helper()
		scEvery(h, declared, declared+12, func() {
			t.Helper()
			scValues(h, "orders", "up", "up")
			scHeldUntil(h, "orders", "site-b", "", declared+15)
			scRoute(h, "orders", model.RouteStateHeld, "site-b/b1")
			scNode(h, "orders", "b1")
		})
		scLogged(h, "level=ERROR", `msg="conflict declared"`, "vpn=orders", "held=site-b")
		scEvery(h, declared+15, declared+21, func() {
			t.Helper()
			scResult(h, "orders", "dr-conflict", "", "")
			h.ExpectReset("orders", model.RejectDRConflict)
		})
	}
	// refused is a conflict without a hold, from the declaration on.
	refused := func(h *harness, declared int) {
		t.Helper()
		scEvery(h, declared, declared+18, func() {
			t.Helper()
			scResult(h, "orders", "dr-conflict", "", "")
			h.ExpectReset("orders", model.RejectDRConflict)
		})
		scLogged(h, "level=ERROR", `msg="conflict declared"`, "vpn=orders", "not seen as active and standby")
	}

	// The table: promotion after 21, a1 confirmed while its VPN is not Up yet,
	// then Up.
	t.Run("A reads Down, then Up", func(t *testing.T) {
		h := lost(t, 22)
		h.At(scSec(24))
		established := h.ExpectNode("orders", "b1")
		boot(h, 30, model.LocalStatusDown)
		// Row 2: confirmed, VPN not Up: value not-up, -> b1.
		h.At(scSec(36))
		h.ExpectVerdict("a1", "active", false)
		scValues(h, "orders", "not-up", "up")
		scResult(h, "orders", "resolved", "site-b", "")
		scNode(h, "orders", "b1")
		h.At(scSec(40))
		h.VPN("a1", "orders", model.LocalStatusUp)
		held(h, 42)
		established.ExpectRelays()
	})

	// A set to standby inside the hold: nothing is refused.
	t.Run("A set to standby inside the hold", func(t *testing.T) {
		h := lost(t, 22)
		boot(h, 30, model.LocalStatusDown)
		h.At(scSec(40))
		h.VPN("a1", "orders", model.LocalStatusUp)
		h.At(scSec(42))
		scHeldUntil(h, "orders", "site-b", "", 57)
		established := h.ExpectNode("orders", "b1")
		h.At(scSec(46))
		h.Demote("orders", "site-a")
		scEvery(h, 48, 63, func() {
			t.Helper()
			scResult(h, "orders", "resolved", "site-b", "site-a")
			scNode(h, "orders", "b1")
		})
		if n := h.Rejects("orders")[model.RejectDRConflict]; n != 0 {
			t.Errorf("t=%v: %v resets with dr-conflict, want none", h.T(), n)
		}
		established.ExpectRelays()
	})

	// a1 reads Up in the round that confirms it, after the refusal from 21:
	// dr-conflict at once.
	t.Run("A reads Up at confirmation, after a refusal", func(t *testing.T) {
		h := lost(t, 22)
		h.At(scSec(24))
		established := h.ExpectNode("orders", "b1")
		boot(h, 30, model.LocalStatusUp)
		refused(h, 36)
		established.ExpectRelays()
	})

	// Promotion while a1 is held: no refusal was published, B is held although
	// a1 reads Up at its confirmation. a1 boots at 36 because the episode of
	// the first conflict (last conflict round 18) closes at 33: only a later
	// confirmation starts a new hold (R30 point 1).
	t.Run("A reads Up at confirmation, promotion while a1 was held", func(t *testing.T) {
		h := lost(t, 10)
		h.At(scSec(21))
		established := h.ExpectNode("orders", "b1")
		boot(h, 36, model.LocalStatusUp)
		held(h, 42)
		established.ExpectRelays()
	})

	// Confirmed inside the episode of the first conflict, at 30: the conflict
	// returns with the deadline of that episode, 27, which has passed.
	t.Run("A returns while the first conflict's episode is open", func(t *testing.T) {
		h := lost(t, 10)
		boot(h, 24, model.LocalStatusUp)
		scEvery(h, 30, 36, func() {
			t.Helper()
			scResult(h, "orders", "dr-conflict", "", "")
			h.ExpectReset("orders", model.RejectDRConflict)
		})
		scLogged(h, "level=ERROR", `msg="conflict returned"`, "vpn=orders", "held=site-b")
	})

	// The exception: B's Up seen in the round at 3 gave one dr-conflict round
	// before 21, which ended the run.
	t.Run("A reads Up at confirmation, promotion seen at 3", func(t *testing.T) {
		h := lost(t, 1)
		h.At(scSec(3))
		scHeldUntil(h, "orders", "site-a", "site-b", 18)
		h.At(scSec(18))
		h.ExpectReset("orders", model.RejectDRConflict)
		h.At(scSec(21))
		established := h.ExpectNode("orders", "b1")
		boot(h, 36, model.LocalStatusUp)
		refused(h, 42)
		established.ExpectRelays()
	})

	// The same for a proxy that started while a1 was down.
	t.Run("proxy started while A was down", func(t *testing.T) {
		h := scStartDR(t, []string{"a1", "b1"}, []string{"orders"}, func(h *harness) {
			h.Down("a1")
			h.VPN("b1", "orders", model.LocalStatusUp)
		})
		established := h.ExpectNode("orders", "b1")
		boot(h, 9, model.LocalStatusUp)
		refused(h, 15)
		established.ExpectRelays()
	})
}

// SC39, a VPN that is not replicated and is configured as replicated: it reads
// Up at both sites.
func TestIntegrationSC39(t *testing.T) {
	const detail = "two active sites, or a VPN not replicated at either; see `pinned_site`"
	upAtB := func(h *harness) { h.VPN("b1", "orders", model.LocalStatusUp) }
	refusedRows := func(h *harness, from, to int) {
		t.Helper()
		scEvery(h, from, to, func() {
			t.Helper()
			scResult(h, "orders", "dr-conflict", "", "")
			h.ExpectReset("orders", model.RejectDRConflict)
			if _, body := h.Get("/status"); !strings.Contains(body, detail) {
				h.t.Errorf("t=%v: /status does not hold the detail %q", h.T(), detail)
			}
		})
	}

	// From a start: at once and always, until pinned_site is set.
	t.Run("from a start, then pinned_site", func(t *testing.T) {
		nodes := []string{"a1", "b1"}
		h := startHarness(t, options{config: scDRConfig(nodes, "orders"), nodes: nodes, before: upAtB})
		h.Zero()
		h.ExpectReset("orders", model.RejectStarting)
		refusedRows(h, 3, 30)
		scLogged(h, "level=ERROR", `msg="conflict declared"`, "vpn=orders", "held=\"none: refused at once\"")

		text := strings.Replace(scDRConfig(nodes, "orders"), "  - name: orders\n", "  - name: orders\n    pinned_site: site-a\n", 1)
		if !h.Reload(text) {
			h.fail("t=%v: the reload with pinned_site was rejected", h.T())
		}
		established := h.ExpectNode("orders", "a1")
		scEvery(h, 33, 39, func() {
			t.Helper()
			scNode(h, "orders", "a1")
		})
		established.ExpectRelays()
	})

	// Served while the other site had no reading: refused at once as well when
	// both read Up (H41).
	t.Run("served while B had no reading", func(t *testing.T) {
		h := scStartDR(t, []string{"a1", "b1"}, []string{"orders"}, func(h *harness) {
			upAtB(h)
			h.SEMPDown("b1")
		})
		established := h.ExpectNode("orders", "a1")
		h.At(scSec(9))
		scNode(h, "orders", "a1")
		h.SEMPUp("b1")
		h.At(scSec(12)) // one A of two at B
		scNode(h, "orders", "a1")
		refusedRows(h, 15, 33)
		scLogged(h, "level=ERROR", `msg="conflict declared"`, "vpn=orders", "not seen as active and standby")
		established.ExpectRelays()
	})

	// The other site was read as not Up before: the served site is held for
	// hold, then refused.
	t.Run("B read Down before", func(t *testing.T) {
		h := scStartDR(t, []string{"a1", "b1"}, []string{"orders"}, func(h *harness) {
			h.VPN("b1", "orders", model.LocalStatusDown)
		})
		established := h.ExpectNode("orders", "a1")
		h.At(scSec(6))
		scResult(h, "orders", "resolved", "site-a", "")
		upAtB(h)
		scEvery(h, 9, 21, func() {
			t.Helper()
			scHeldUntil(h, "orders", "site-a", "", 24)
			scRoute(h, "orders", model.RouteStateHeld, "site-a/a1")
			scNode(h, "orders", "a1")
		})
		refusedRows(h, 24, 30)
		established.ExpectRelays()
	})
}

// SC44, controlled HA failover on the active site, a1 to a2 at T = 4, DR
// steady.
func TestIntegrationSC44(t *testing.T) {
	h := scDR(t, []string{"a1", "a2", "b1", "b2"})

	// Row 0: release; -> a1.
	h.Standby("a1")
	h.VPN("a1", "orders", model.LocalStatusDown)
	established := h.ExpectNode("orders", "a1")

	// Row 3: a1 ACTIVE*, its own reading not-up: reset vpn-not-up.
	h.At(scSec(3))
	h.ExpectVerdict("a1", "active", true)
	h.ExpectVerdict("a2", "not-active", false)
	h.ExpectSite("site-a", "resolved", "a1", "")
	scValues(h, "orders", "not-up", "standby")
	h.ExpectReset("orders", model.RejectVPNNotUp)

	h.At(scSec(4))
	h.Active("a2")
	h.VPN("a2", "orders", model.LocalStatusUp)

	// Row 6: Unresolved(none-active), value none: reset none-active.
	h.At(scSec(6))
	h.ExpectVerdict("a1", "not-active", false)
	h.ExpectVerdict("a2", "not-active", false)
	h.ExpectSite("site-a", "unresolved", "", "none-active")
	scValues(h, "orders", "none", "standby")
	h.ExpectReset("orders", model.RejectNoneActive)

	// Row 9: Resolved(a2): -> a2.
	scEvery(h, 9, 15, func() {
		t.Helper()
		h.ExpectVerdict("a2", "active", false)
		h.ExpectSite("site-a", "resolved", "a2", "")
		scValues(h, "orders", "up", "standby")
		scResult(h, "orders", "resolved", "site-a", "site-b")
		scNode(h, "orders", "a2")
	})
	established.ExpectRelays()
	for _, n := range []string{"b1", "b2"} {
		if got := h.Accepted(n); got != 0 {
			t.Errorf("the node %s of the standby site accepted %d connections, want 0", n, got)
		}
	}
}

// SC61, show redundancy answers but the VPN list fails or exceeds the timeout:
// the node stays confirmed, its readings end 21 s after the last good list.
// The mirror case is P1 failing while the list answers.
func TestIntegrationSC61(t *testing.T) {
	failList := func(s *fakebroker.Script) {
		s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, ExecuteCode: "fail"}
	}
	for _, tc := range []struct {
		name  string
		hangs bool
		fault func(h *harness)
		class string // of the WARN
	}{
		{"the list exceeds the timeout", true, func(h *harness) { h.Hang("a1", model.ProbeMessageVPN) }, "timeout"},
		{"the list fails", false, func(h *harness) { h.Update("a1", failList) }, "execute"},
		{"the list stops before its last page", false, func(h *harness) {
			h.Update("a1", func(s *fakebroker.Script) {
				s.Paging = fakebroker.Paging{PageSize: 1}
				s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, FromPage: 1, ExecuteCode: "fail"}
			})
		}, "execute"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := scStartDR(t, []string{"a1", "b1"}, []string{"orders", "audit"}, scAuditAtB)
			established := h.ExpectNode("orders", "a1")
			tc.fault(h)

			// Confirmed by P1, served on the kept reading until 21.
			scEvery(h, 3, 18, func() {
				t.Helper()
				h.ExpectVerdict("a1", "active", false)
				h.ExpectSite("site-a", "resolved", "a1", "")
				scValues(h, "orders", "up", "standby")
				scRoute(h, "orders", model.RouteStateDial, "site-a/a1")
				scNode(h, "orders", "a1")
				scNode(h, "audit", "b1")
			})
			scLogged(h, "level=WARN", `msg="semp probe failed"`, "node=a1", "probe=message-vpn", "class="+tc.class)
			// 21: the readings end, for the VPNs served there.
			if tc.hangs {
				publish := scOpenTick(h)
				h.ExpectReset("orders", model.RejectSignalLost)
				publish()
			}
			scEvery(h, 21, 27, func() {
				t.Helper()
				h.ExpectVerdict("a1", "active", false)
				h.ExpectSite("site-a", "resolved", "a1", "")
				scValues(h, "orders", "none", "standby")
				h.ExpectReset("orders", model.RejectSignalLost)
				scNode(h, "audit", "b1")
			})

			// Until the list answers again: no confirmation is needed.
			if tc.hangs {
				h.Answer("a1")
			} else {
				h.Update("a1", func(s *fakebroker.Script) {
					s.Paging, s.Failure = fakebroker.Paging{}, fakebroker.Failure{}
				})
			}
			h.At(scSec(30))
			scValues(h, "orders", "up", "standby")
			scNode(h, "orders", "a1")
			established.ExpectRelays()
		})
	}

	t.Run("mirror: P1 fails, the list answers", func(t *testing.T) {
		h := scDR(t, []string{"a1", "b1"})
		established := h.ExpectNode("orders", "a1")
		h.Update("a1", func(s *fakebroker.Script) {
			s.Failure = fakebroker.Failure{Kind: model.ProbeRedundancy, ExecuteCode: "fail"}
		})
		h.At(scSec(3))
		h.ExpectVerdict("a1", "active", true)
		scNode(h, "orders", "a1")
		scEvery(h, 6, 18, func() {
			t.Helper()
			h.ExpectSite("site-a", "held", "a1", "")
			scRoute(h, "orders", model.RouteStateHeld, "site-a/a1")
			scNode(h, "orders", "a1")
		})
		scEvery(h, 21, 24, func() {
			t.Helper()
			h.ExpectSite("site-a", "unresolved", "", "signal-lost")
			h.ExpectReset("orders", model.RejectSignalLost)
		})
		established.ExpectRelays()
	})
}

// SC63, an overlap that clears inside the conflict hold refuses nothing.
func TestIntegrationSC63(t *testing.T) {
	// DR: promotion before demotion, with the demotion 10 s after.
	t.Run("dr", func(t *testing.T) {
		h := scDR(t, []string{"a1", "b1"})
		established := h.ExpectNode("orders", "a1")

		// Row 0: B set active: -> a1.
		h.Promote("orders", "site-b")
		scNode(h, "orders", "a1")

		// Rows 3 to 10: conflict, site A held until 18.
		scEvery(h, 3, 9, func() {
			t.Helper()
			scValues(h, "orders", "up", "up")
			scHeldUntil(h, "orders", "site-a", "site-b", 18)
			scRoute(h, "orders", model.RouteStateHeld, "site-a/a1")
			scNode(h, "orders", "a1")
		})
		h.At(scSec(10))
		h.Demote("orders", "site-a")
		scNode(h, "orders", "a1")

		// Rows 12 to 24: site B; the episode stays open until 24.
		scEvery(h, 12, 27, func() {
			t.Helper()
			scValues(h, "orders", "standby", "up")
			scResult(h, "orders", "resolved", "site-b", "site-a")
			scNode(h, "orders", "b1")
			if h.T() < scSec(24) {
				scNotLogged(h, `msg="conflict episode closed"`)
			} else {
				scLogged(h, `msg="conflict episode closed"`)
			}
		})
		scNoRejects(h, "orders")
		established.ExpectRelays()
	})

	t.Run("ha", scOverlapHA)
}

// A dr group with one node per site: steady state, then one switchover.
func TestIntegrationDROneNodePerSite(t *testing.T) {
	h := scDR(t, []string{"a1", "b1"})
	scEvery(h, 0, 9, func() {
		t.Helper()
		h.ExpectSite("site-a", "resolved", "a1", "")
		h.ExpectSite("site-b", "resolved", "b1", "")
		for _, site := range []string{"site-a", "site-b"} {
			if s := h.Site(site).StandbyNode; s != "" {
				t.Errorf("t=%v: %s has standby node %q, want none", h.T(), site, s)
			}
		}
		scResult(h, "orders", "resolved", "site-a", "site-b")
		scRoute(h, "orders", model.RouteStateDial, "site-a/a1")
		scNode(h, "orders", "a1")
	})
	if got := h.Accepted("b1"); got != 0 {
		t.Errorf("t=%v: b1 accepted %d connections, want 0", h.T(), got)
	}
	established := h.ExpectNode("orders", "a1")

	h.Switchover("orders", "site-a", "site-b")
	h.At(scSec(12))
	scResult(h, "orders", "resolved", "site-b", "site-a")
	scRoute(h, "orders", model.RouteStateDial, "site-b/b1")
	scNode(h, "orders", "b1")
	established.ExpectRelays()
}

// A dr group of 2 + 1 nodes: steady state, then an HA failover on the pair.
func TestIntegrationDRAsymmetricGroup(t *testing.T) {
	// audit is active at the one-node site, so that clients reach b1 too.
	h := scStartDR(t, []string{"a1", "a2", "b1"}, []string{"orders", "audit"}, scAuditAtB)
	scEvery(h, 0, 9, func() {
		t.Helper()
		h.ExpectSite("site-a", "resolved", "a1", "")
		h.ExpectSite("site-b", "resolved", "b1", "")
		if a, b := h.Site("site-a").StandbyNode, h.Site("site-b").StandbyNode; a != "a2" || b != "" {
			t.Errorf("t=%v: standby nodes %q and %q, want a2 and none", h.T(), a, b)
		}
		scResult(h, "orders", "resolved", "site-a", "site-b")
		scNode(h, "orders", "a1")
		scNode(h, "audit", "b1")
	})
	if got := h.Accepted("a2"); got != 0 {
		t.Errorf("t=%v: a2 accepted %d connections, want 0", h.T(), got)
	}
	established := h.ExpectNode("orders", "a1")

	// The pair fails over just after the round at 9.
	h.Failover("a1", "a2")
	h.At(scSec(12))
	h.ExpectReset("orders", model.RejectVPNNotUp)
	scNode(h, "audit", "b1")
	h.At(scSec(15))
	h.ExpectSite("site-a", "resolved", "a2", "")
	scResult(h, "orders", "resolved", "site-a", "site-b")
	scRoute(h, "orders", model.RouteStateDial, "site-a/a2")
	scNode(h, "orders", "a2")
	scNode(h, "audit", "b1")

	// Then a DR switchover from the pair to the one node.
	h.Switchover("orders", "site-a", "site-b")
	h.At(scSec(18))
	scResult(h, "orders", "resolved", "site-b", "site-a")
	scNode(h, "orders", "b1")
	established.ExpectRelays()
}
