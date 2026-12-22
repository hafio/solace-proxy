package state

import (
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The scenarios of docs/plan/scenarios.md 4.2 to 4.4 (dr mode), each
// replayed at the times its table gives.

// The steady states of the dr shapes (scenarios.md 4.2 and 4.3): orders is
// active at A and standby at B, audit the other way round; the HA-standby
// node of a site reads Down.
const (
	steadyDR11 = "a1=A/Up,Standby b1=A/Standby,Up"
	steadyDR22 = "a1=A/Up,Standby a2=N/Down,Down b1=A/Standby,Up b2=N/Down,Down"
	steadyDR21 = "a1=A/Up,Standby a2=N/Down,Down b1=A/Standby,Up"
)

func dr11(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, dr11Settings())
	f.steady(steadyDR11)
	return f
}

func dr22(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, dr22Settings())
	f.steady(steadyDR22)
	return f
}

func dr21(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, dr21Settings())
	f.steady(steadyDR21)
	return f
}

func TestSC31SteadyStateMixedRoles(t *testing.T) {
	f := dr11(t)
	const want = "a1=ACTIVE b1=ACTIVE @orders.val=Up/Standby @audit.val=Standby/Up @orders=A/B @audit=B/A " +
		"orders=dial(a1) audit=dial(b1) orders.sa=dial(b1) orders.as=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"
	f.run(
		step{at: 3, want: want},
		// #config-sync in the same reply is ignored (M8, R4).
		step{at: 6, in: "a1=A/Up,Standby,#config-sync:Up b1=A/Standby,Up,#config-sync:Up", want: want},
	)
	if len(f.store.Snapshot().VPNs()) != 2 {
		t.Errorf("a VPN that is not configured reached the snapshot")
	}
}

func TestSC32ControlledSwitchoverOfOneVPN(t *testing.T) {
	f := dr11(t)
	f.run(
		step{at: 3, in: "a1=A/Standby,Standby", want: "@orders.val=Standby/Standby @orders=refuse(none-active) orders=refuse(none-active) audit=dial(b1)",
			logs: []string{"INFO " + MsgVPNResult + "|vpn=orders", "INFO " + MsgRouteTarget + "|listener=orders"}},
		step{at: 6, want: "orders=refuse(none-active)"},
		// P = 7: B is set active; it reads Down first (U10), then Up.
		step{at: 9, in: "b1=A/Down,Up", want: "@orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
		step{at: 12, in: "b1=A/Up,Up", want: "@orders=B/A orders=dial(b1)",
			logs: []string{"INFO " + MsgRouteTarget + "|listener=orders|to=b/b1"}},
	)
}

func TestSC33SwitchoverOfAllVPNs(t *testing.T) {
	f := dr11(t)
	f.run(
		// Each VPN's refusal window follows the operator's order of steps.
		step{at: 3, in: "a1=A/Standby,Standby", want: "orders=refuse(none-active) audit=dial(b1)"},
		step{at: 6, in: "b1=A/Up,Standby", want: "@orders=B/A orders=dial(b1) audit=refuse(none-active)"},
		step{at: 9, in: "a1=A/Standby,Up", want: "orders=dial(b1) @audit=A/B audit=dial(a1)"},
	)
}

func TestSC34ActiveSiteLost(t *testing.T) {
	lost := func(t *testing.T) *fixture {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE @orders.val=Up~21/Standby orders=dial(a1,21)"},
			step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21) @orders.val=Up~21/Standby orders=held(a1,21)"},
		)
		return f
	}
	t.Run("nobody promotes, then P after 21", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 21, want: "A=Unresolved(signal-lost) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
			step{at: 24, want: "orders=refuse(signal-lost)"},
			// P = 25: B reads Up; served from the round after P.
			step{at: 27, in: "b1=A/Up,Up", want: "@orders.val=none/Up @orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("P = 10", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,21) orders=held(a1,21)"},
			// Up kept / Up: conflict, site A held until 27; the route's
			// deadline is the earlier end of a1's hold and kept reading.
			step{at: 12, in: "b1=A/Up,Up", want: "@orders.val=Up~21/Up @orders=held(A/B,27) orders=held(a1,21)",
				logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=a"}},
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost)"},
			// The round at 21 ends a1's reading and the conflict with it.
			step{at: 21, lag: 2, want: "A=Unresolved(signal-lost) @orders.val=none/Up @orders=B/- orders=dial(b1)",
				decide: "orders=dial(b1)"},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
			t.Errorf("WARN logged %d times, the conflict deadline never came", n)
		}
	})
	t.Run("B's Up seen in the round at 6: a tie", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			// The conflict deadline is 21, as the end of the hold and of the
			// kept reading: the tie gives the conflict reason (R24).
			step{at: 6, in: "a1=timeout b1=A/Up,Up", want: "A=Held(a1,21) @orders=held(A/B,21) orders=held(a1,21,dr-conflict)"},
			step{at: 18, want: "orders=held(a1,21,dr-conflict)"},
			step{at: 21, clock: true, decide: "orders=refuse(dr-conflict)"},
			step{at: 21, want: "@orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("the conflict deadline comes first", func(t *testing.T) {
		f := dr11(t)
		f.run(
			// B's Up is seen in a1's pending round: the conflict deadline is
			// 18, before the end of a1's hold and kept reading (21).
			step{at: 3, in: "a1=pending b1=A/Up,Up", want: "a1=ACTIVE @orders=held(A/B,18) orders=held(a1,18,dr-conflict)"},
			step{at: 6, in: "a1=timeout", want: "A=Held(a1,21) orders=held(a1,18,dr-conflict)"},
			step{at: 15, want: "orders=held(a1,18,dr-conflict)"},
			step{at: 18, clock: true, decide: "orders=refuse(dr-conflict)"},
			step{at: 18, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)",
				logs: []string{"WARN " + MsgConflictRefuse + "|vpn=orders"}},
			step{at: 21, want: "@orders=B/- orders=dial(b1)"},
		)
	})
}

func TestSC35FailedSiteReturnsStillActive(t *testing.T) {
	// After SC34's promotion: a1 is down, b1 serves orders.
	f := newFixture(t, dr11Settings())
	f.steady("a1=connect b1=A/Up,Up")
	f.run(
		step{at: 1, clock: true, want: "A=Unresolved(signal-lost) @orders=B/- orders=dial(b1)"},
		// First answer A: UNKNOWN, no resolved node: none.
		step{at: 3, in: "a1=A/Down,Standby", want: "a1=UNKNOWN @orders.val=none/Up @orders=B/- orders=dial(b1)"},
		// Confirmed, VPN not Up yet: not-up. Site A is read as other than Up
		// beside the dial of B: the VPN is seen settled (R30 point 2).
		step{at: 6, want: "a1=ACTIVE @orders.val=not-up/Up @orders=B/- @orders.seen=true orders=dial(b1)"},
		// Up at both: the declaration; b1 served before it, so B is held.
		step{at: 9, in: "a1=A/Up,Standby", want: "@orders.val=Up/Up @orders=held(B/-,24) orders=held(b1,24,dr-conflict)",
			logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=b|deadline="}},
		step{at: 21, want: "orders=held(b1,24,dr-conflict)", nologs: []string{"ERROR", "WARN"}},
		step{at: 24, clock: true, decide: "orders=refuse(dr-conflict)"},
		step{at: 24, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)", logs: []string{"WARN " + MsgConflictRefuse}},
		step{at: 27, want: "orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
	)
	t.Run("the VPN reads Up from the node's confirmation: refused at once", func(t *testing.T) {
		// SC34 with no promotion inside the hold: orders is refused with
		// signal-lost from 21, which ends its run of dial results. B is
		// promoted at 24 while A has no value, and a1 returns at 27 with the
		// VPN Up in its first reading. No round read site A as other than
		// Up beside the dial of B: nothing is held (R30 point 2, H41).
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21) orders=held(a1,21)"},
			step{at: 21, want: "@orders=refuse(signal-lost) @orders.seen=false orders=refuse(signal-lost)"},
			step{at: 24, in: "b1=A/Up,Up", want: "@orders=B/- @orders.seen=false orders=dial(b1)"},
			step{at: 27, in: "a1=A/Up,Standby", want: "a1=UNKNOWN @orders=B/- orders=dial(b1)"},
			step{at: 30, want: "a1=ACTIVE @orders.val=Up/Up @orders=refuse(dr-conflict) @orders.ep=30-45:- orders=refuse(dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=\"" + HeldNotSettled + "\""}},
			step{at: 45, want: "orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
		)
	})
}

func TestSC36PromotionBeforeDemotion(t *testing.T) {
	t.Run("B read Standby before Up; A demoted within the hold", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18) orders=held(a1,18,dr-conflict) orders.sa=held(b1,18,dr-conflict)"},
			step{at: 12, in: "a1=A/Standby,Standby", want: "@orders=B/A orders=dial(b1)"},
		)
	})
	t.Run("A still Up at the deadline", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=A/Up,Up", want: "orders=held(a1,18,dr-conflict)"},
			step{at: 15, want: "orders=held(a1,18,dr-conflict)"},
			step{at: 18, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict) orders.sa=refuse(dr-conflict)"},
		)
	})
	t.Run("B read Down before Up", func(t *testing.T) {
		f := dr11(t)
		f.run(
			// Activation not done: site A, no standby site.
			step{at: 3, in: "b1=A/Down,Up", want: "@orders=A/- orders=dial(a1) orders.sa=refuse(standby-unavailable)"},
			// The held picture had no standby site.
			step{at: 6, in: "b1=A/Up,Up", want: "@orders=held(A/-,21) orders=held(a1,21,dr-conflict) " +
				"orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"},
		)
	})
}

func TestSC37VPNShutDownAtActiveSite(t *testing.T) {
	f := dr11(t)
	f.run(
		step{at: 3, in: "a1=A/Disabled,Standby", want: "@orders.val=not-up/Standby @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
		// Disabled never counts toward a conflict.
		step{at: 6, in: "b1=A/Up,Up", want: "@orders.val=not-up/Up @orders=B/- @orders.open=false orders=dial(b1)"},
	)
}

func TestSC38VPNAbsentAtOneSite(t *testing.T) {
	t.Run("absent at the standby site", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "b1=A/-,Up", want: "@orders.val=Up/not-up @orders=A/- orders=dial(a1) " +
			"orders.sa=refuse(standby-unavailable) @orders.absent=false"})
	})
	t.Run("absent at the active site", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/-,Standby", want: "@orders.val=not-up/Standby @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"})
	})
	t.Run("a failed reply is not absence", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "b1=A/parse", want: "@orders.val=Up/Standby~21 @orders=A/B orders=dial(a1)"})
	})
}

func TestSC39VPNNotReplicatedConfiguredAsReplicated(t *testing.T) {
	t.Run("from a start", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Up,Standby b1=A/Up,Up", want: "orders=refuse(starting)"},
			// Nothing was served before, so nothing is held: dr-conflict at
			// once, after the starting of warm-up.
			step{at: 3, want: "@orders=refuse(dr-conflict) @orders.ep=3-18:- orders=refuse(dr-conflict) warm=false",
				logs: []string{"ERROR " + MsgConflict + "|vpn=orders|held=\"" + HeldNone + "\""}},
			step{at: 6, want: "orders=refuse(dr-conflict) orders.sa=refuse(dr-conflict)"},
			step{at: 30, want: "orders=refuse(dr-conflict)"},
		)
		v, _ := f.store.Snapshot().VPN("orders")
		if !strings.HasPrefix(v.Result.Detail, "two active sites, or a VPN not replicated at either; see `pinned_site`") {
			t.Errorf("detail = %q", v.Result.Detail)
		}
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
			t.Errorf("WARN logged %d times with nothing held", n)
		}
	})
	t.Run("served while the other site was unread", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady("a1=A/Up,Standby b1=connect")
		f.run(
			step{at: 1, clock: true, want: "@orders=A/- @orders.seen=false orders=dial(a1)"},
			step{at: 3, in: "b1=A/Up,Up", want: "b1=UNKNOWN orders=dial(a1)"},
			// The first reading of site B is Up: no round read it as other
			// than Up beside the dial of A, so nothing is held (R30 point 2,
			// H41). A site read as not Up first gives the hold: TestSC36,
			// "B read Down before Up".
			step{at: 6, want: "@orders=refuse(dr-conflict) @orders.ep=6-21:- orders=refuse(dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|vpn=orders|held=\"" + HeldNotSettled + "\""}},
			step{at: 21, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
		)
	})
}

func TestSC40DMRVPNStaysDownAfterPromotion(t *testing.T) {
	f := dr11(t)
	f.run(
		step{at: 3, in: "a1=A/Standby,Standby b1=A/Down,Up", want: "@orders.val=Standby/not-up @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
		step{at: 6, in: "b1=A/Up,Up", want: "@orders=B/A orders=dial(b1)"},
	)
}

func TestSC41SempLostOnActiveSiteNode(t *testing.T) {
	t.Run("a failure at once", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=connect", want: "a1=ACTIVE* @orders.val=Up~21/Standby orders=dial(a1,21) audit=dial(b1)"},
			step{at: 6, want: "a1=UNKNOWN A=Held(a1,21) @orders.val=Up~21/Standby orders=held(a1,21)",
				logs: []string{"INFO " + MsgHoldStart}},
			step{at: 18, want: "orders=held(a1,21) audit=dial(b1)"},
			step{at: 21, want: "A=Unresolved(signal-lost) @orders.val=none/Standby @orders=refuse(signal-lost) " +
				"orders=refuse(signal-lost) @audit=B/- audit=dial(b1)", logs: []string{"INFO " + MsgKeptEnd}},
			// SEMP readable again: confirmed 3 to 6 s later.
			step{at: 24, in: "a1=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 27, want: "orders=dial(a1)"},
		)
	})
	t.Run("a slow VPN list before the fault", func(t *testing.T) {
		// The list was pending in the round of a1's last A: the last
		// current round is the one at -3, so a1's readings end at 18, one
		// interval before the hold (R29, TM11).
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: -9, in: steadyDR11}, step{at: -6, in: "a1=A/pending"},
			step{at: -3, in: "a1=A/Up,Standby"}, step{at: 0, in: "a1=A/pending", want: "@orders.val=Up~18/Standby orders=dial(a1,18)"},
			step{at: 3, in: "a1=connect"},
			step{at: 6, want: "A=Held(a1,21) @orders.val=Up~18/Standby orders=held(a1,18)"},
			step{at: 15, want: "orders=held(a1,18)"},
			step{at: 18, want: "A=Held(a1,21) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
		)
	})
}

func TestSC42SempLostOnStandbySiteNode(t *testing.T) {
	t.Run("orders stays on site A", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=connect", want: "@orders.val=Up/Standby~21 @orders=A/B orders=dial(a1) orders.sa=dial(b1,21) audit=dial(b1,21)"},
			step{at: 6, want: "B=Held(b1,21) orders=dial(a1) orders.sa=held(b1,21) audit=held(b1,21)"},
			// B's Standby ends: Up at exactly one site either way.
			step{at: 21, want: "B=Unresolved(signal-lost) @orders.val=Up/none @orders=A/- orders=dial(a1) " +
				"orders.sa=refuse(standby-unavailable) audit=refuse(signal-lost)"},
		)
	})
	t.Run("a controlled switchover is not seen", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=connect"}, step{at: 6},
			// A set standby, B set active: Standby / Standby kept.
			step{at: 9, in: "a1=A/Standby,Standby", want: "@orders.val=Standby/Standby~21 @orders=refuse(none-active) orders=refuse(none-active)"},
			step{at: 21, want: "@orders.val=Standby/none @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
		)
	})
}

func TestSC43SempLostOnBothSitesNodes(t *testing.T) {
	f := dr11(t)
	f.run(
		step{at: 3, in: "a1=connect b1=connect", logs: []string{"ERROR " + MsgOutage}},
		step{at: 6, want: "A=Held(a1,21) B=Held(b1,21) orders=held(a1,21) audit=held(b1,21)"},
		step{at: 18, want: "orders=held(a1,21)"},
		step{at: 21, want: "orders=refuse(signal-lost) audit=refuse(signal-lost) orders.sa=refuse(signal-lost)"},
		step{at: 24, in: steadyDR11, want: "orders=refuse(signal-lost)", logs: []string{"INFO " + MsgOutageEnd}},
		step{at: 27, want: "orders=dial(a1) audit=dial(b1)"},
	)
}

func TestSC44ControlledHAFailoverOnActiveSite(t *testing.T) {
	t.Run("a1 reads Down from the release", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// vpn-not-up while a1 is the suspect target (one round) ...
			step{at: 3, in: "a1=N/Down,Down", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) @orders.val=not-up/Standby orders=refuse(vpn-not-up)"},
			// ... then none-active from the round in which a1 leaves ACTIVE
			// until a2 is confirmed.
			step{at: 6, in: "a2=A/Up,Standby", want: "a1=NOT_ACTIVE a2=NOT_ACTIVE A=Unresolved(none-active) @orders.val=none/Standby orders=refuse(none-active)"},
			step{at: 9, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2) orders.as=dial(a1)"},
		)
	})
	t.Run("a takeover before the first round after the release", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=N/Down,Down a2=A/Up,Standby", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) orders=refuse(vpn-not-up)"},
			// a2 is confirmed in the round in which a1 leaves: no
			// none-active round.
			step{at: 6, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2) orders.as=dial(a1)"},
		)
		if n := f.countLogs("INFO " + MsgSiteResult + "|result=Unresolved"); n != 0 {
			t.Errorf("site A was unresolved %d times", n)
		}
	})
	t.Run("a1 still reads Up in the round at 3", func(t *testing.T) {
		f := dr22(t)
		f.run(step{at: 3, in: "a1=N/Up,Standby", want: "a1=ACTIVE* @orders.val=Up/Standby orders=dial(a1)"})
	})
}

func TestSC45UncontrolledHAFailoverOnActiveSite(t *testing.T) {
	crash := func(t *testing.T) *fixture {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=pending", want: "orders=dial(a1,21)"},
			// a1's Up is kept while a1 is the resolved node.
			step{at: 6, in: "a1=timeout", want: "A=Held(a1,21) @orders.val=Up~21/Standby orders=held(a1,21)"},
		)
		return f
	}
	t.Run("a2 confirmed within the hold", func(t *testing.T) {
		f := crash(t)
		f.run(
			step{at: 9, in: "a2=A/Up,Standby", want: "a2=NOT_ACTIVE A=Held(a1,21) orders=held(a1,21)"},
			// From its confirmation a2's own reading is used.
			step{at: 12, want: "a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)"},
		)
	})
	t.Run("a2 not confirmed by the end of the hold", func(t *testing.T) {
		f := crash(t)
		f.run(
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, want: "A=Unresolved(signal-lost) orders=refuse(signal-lost)"},
			step{at: 24, in: "a2=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 27, want: "A=Resolved(a2) orders=dial(a2)"},
		)
	})
}

func TestSC46HAFailoverOnStandbySite(t *testing.T) {
	f := dr22(t)
	f.run(
		// b1 after the release reads Down while it is still the resolved
		// node: B's value is not-up and there is no standby site.
		step{at: 3, in: "b1=N/Down,Down", want: "b1=ACTIVE* B=Resolved(b1) @orders.val=Up/not-up @orders=A/- orders=dial(a1) " +
			"orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"},
		// none once b1 has left ACTIVE.
		step{at: 6, in: "b2=A/Standby,Up", want: "b1=NOT_ACTIVE B=Unresolved(none-active) @orders.val=Up/none orders=dial(a1) " +
			"orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"},
		step{at: 9, want: "B=Resolved(b2) B.sb=b1 @orders=A/B orders=dial(a1) orders.sa=dial(b2) orders.ss=dial(b1) audit=dial(b2)"},
	)
}

func TestSC47HAFailoverAndDRSwitchTogether(t *testing.T) {
	t.Run("a1 dies and B is promoted while a1 is held, then A returns still active", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			step{at: 6, in: "a1=timeout", want: "A=Held(a1,21) orders=held(a1,21)"},
			step{at: 9, in: "b1=A/Up,Up", want: "@orders=held(A/B,24) orders=held(a1,21)"},
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, want: "A=Unresolved(signal-lost) @orders=B/- orders=dial(b1) @orders.open=true"},
			step{at: 24}, step{at: 27}, step{at: 30, want: "@orders.open=true"},
			// No round has seen the conflict since 18, for `hold`.
			step{at: 33, want: "@orders.open=false orders=dial(b1)", logs: []string{"INFO " + MsgEpisodeClosed + "|vpn=orders"}},
			// A returns still active: SC35, a new conflict that holds B.
			step{at: 36, in: "a1=A/Up,Standby", want: "a1=UNKNOWN orders=dial(b1)"},
			step{at: 39, want: "a1=ACTIVE @orders=held(B/-,54) orders=held(b1,54,dr-conflict)"},
			step{at: 54, want: "orders=refuse(dr-conflict)"},
		)
	})
	t.Run("A set standby and B active while B's own HA failover runs", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// B's resolved node does not read Up ...
			step{at: 3, in: "a1=A/Standby,Standby b1=N/Down,Down", want: "b1=ACTIVE* @orders.val=Standby/not-up orders=refuse(vpn-not-up)"},
			// ... then B is unresolved: B's reason.
			step{at: 6, in: "b2=A/Up,Up", want: "B=Unresolved(none-active) @orders=refuse(none-active) orders=refuse(none-active)"},
			step{at: 9, want: "B=Resolved(b2) @orders=B/A orders=dial(b2)"},
		)
	})
	t.Run("B unresolved meanwhile", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=A/Standby,Standby b1=N/Down,Down"},
			// B's reason, for as long as no node of B is confirmed.
			step{at: 6, want: "B=Unresolved(none-active) @orders=refuse(none-active) orders=refuse(none-active)"},
			step{at: 9, want: "B=Unresolved(none-active) @orders=refuse(none-active) orders=refuse(none-active)"},
		)
	})
}

func TestSC48SempLostOnHAActiveNodeOfActiveSite(t *testing.T) {
	t.Run("no HA event", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=connect"},
			step{at: 6, want: "A=Held(a1,21) a2=NOT_ACTIVE orders=held(a1,21)"},
			// a2's reading is not used for routing (R19).
			step{at: 21, want: "A=Unresolved(signal-lost) @orders.val=none/Standby orders=refuse(signal-lost)"},
			step{at: 24, in: "a1=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 27, want: "orders=dial(a1)"},
		)
		// What a2's P1 says about its mate is shown only (R17).
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a2"})
		if !n.Mate.Known || !n.Mate.Active {
			t.Errorf("mate view of a2 = %+v", n.Mate)
		}
	})
	t.Run("HA failover meanwhile", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6},
			step{at: 9, in: "a2=A/Up,Standby", want: "orders=held(a1,21)"},
			step{at: 12, want: "A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)"},
		)
	})
}

func TestSC49SempLostOnBothNodesOfOneSite(t *testing.T) {
	f := dr22(t)
	f.run(
		step{at: 3, in: "a1=connect a2=connect", nologs: []string{"ERROR"}},
		step{at: 6, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21) orders=held(a1,21) audit=dial(b1)"},
		step{at: 21, want: "A=Unresolved(signal-lost) orders=refuse(signal-lost) @audit=B/- audit=dial(b1)"},
	)
}

func TestSC50NoHAActiveNodeAtSite(t *testing.T) {
	t.Run("both nodes read N", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// The suspect is dialled while its own VPN reads Up.
			step{at: 3, in: "a1=N/Up,Standby", want: "a1=ACTIVE* orders=dial(a1)"},
			step{at: 6, in: "a1=N/Down,Down", want: "A=Unresolved(none-active) @orders.val=none/Standby @orders=refuse(none-active) " +
				"orders=refuse(none-active) audit=dial(b1)"},
		)
	})
	t.Run("both nodes read N, the suspect's VPN is not Up", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=N/Down,Down", want: "a1=ACTIVE* orders=refuse(vpn-not-up) audit=dial(b1)"},
			step{at: 6, want: "A=Unresolved(none-active) orders=refuse(none-active) audit=dial(b1)"},
		)
	})
	t.Run("both nodes silent", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=timeout a2=timeout"},
			step{at: 6, want: "A=Held(a1,21) orders=held(a1,21)"},
			step{at: 21, want: "orders=refuse(signal-lost) audit=dial(b1)"},
		)
	})
}

func TestSC51ProxyCutOffFromOneSite(t *testing.T) {
	cut := func(t *testing.T) *fixture {
		f := dr22(t)
		f.run(step{at: 3, in: "a1=timeout a2=timeout"})
		return f
	}
	t.Run("no promotion", func(t *testing.T) {
		f := cut(t)
		f.run(
			step{at: 6, want: "A=Held(a1,21) orders=held(a1,21)"},
			step{at: 21, want: "@orders.val=none/Standby orders=refuse(signal-lost) audit=dial(b1)"},
		)
	})
	t.Run("a promotion while A is held", func(t *testing.T) {
		f := cut(t)
		f.run(
			step{at: 6},
			// A, the site served before, is held.
			step{at: 9, in: "b1=A/Up,Up", want: "@orders=held(A/B,24) orders=held(a1,21)"},
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 21, want: "@orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("the conflict deadline comes first", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// The promotion is seen in the round of a1's first failure.
			step{at: 3, in: "a1=timeout a2=timeout b1=A/Up,Up", want: "a1=ACTIVE* @orders=held(A/B,18) orders=held(a1,18,dr-conflict)"},
			step{at: 6, want: "A=Held(a1,21) orders=held(a1,18,dr-conflict)"},
			step{at: 18, want: "orders=refuse(dr-conflict)"},
			step{at: 21, want: "orders=dial(b1)"},
		)
	})
}

func TestSC52SlotAvailability(t *testing.T) {
	f := dr21(t)
	f.run(step{at: 3, want: "orders=dial(a1) orders.as=dial(a2) orders.sa=dial(b1) orders.ss=refuse(standby-unavailable) " +
		"audit=dial(b1) audit.as=refuse(standby-unavailable) audit.sa=dial(a1) audit.ss=dial(a2)"})
}

func TestSC53VPNActiveOnOneNodeSiteLost(t *testing.T) {
	lost := func(t *testing.T) *fixture {
		f := dr21(t)
		f.run(
			step{at: 3, in: "b1=pending"},
			step{at: 6, in: "b1=timeout", want: "B=Held(b1,21) audit=held(b1,21)"},
		)
		return f
	}
	t.Run("promoted after the hold", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 21, want: "audit=refuse(signal-lost)"},
			step{at: 24, in: "a1=A/Up,Up", want: "@audit=A/- audit=dial(a1) audit.as=dial(a2)"},
		)
	})
	t.Run("promoted while b1 is held", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 9, in: "a1=A/Up,Up", want: "@audit=held(B/A,24) audit=held(b1,21)"},
			step{at: 18, want: "audit=held(b1,21)"},
			step{at: 21, clock: true, decide: "audit=refuse(signal-lost)"},
			step{at: 21, want: "@audit=A/- audit=dial(a1) audit.as=dial(a2)"},
		)
	})
}

// TestSC71PositiveConfirmationInDRMode replays the `dr` cases of SC71
// (scenarios.md 4.9): an inconclusive round resolves the node with the fresh
// A (R13 rule 1, H40), the value of a VPN at the site moves with it to that
// node's own reading (R19), and the kept readings of the old target end
// (R29).
func TestSC71PositiveConfirmationInDRMode(t *testing.T) {
	t.Run("a: the newcomer's VPN does not read Up yet", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a2=A/Down,Down", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) @orders.val=Up/Standby @orders=A/B orders=dial(a1)"},
			// a2 is confirmed while a1's answers are running: Resolved(a2), and
			// the value at A is a2's own reading, not-up (R21 rule 4). Every
			// slot of orders is refused; audit keeps its active site B and
			// loses its standby site.
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=- A.ep=- @orders.val=not-up/Standby @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up) orders.as=refuse(vpn-not-up) orders.sa=refuse(vpn-not-up) orders.ss=refuse(vpn-not-up) @audit.val=not-up/Up @audit=B/- audit=dial(b1) audit.sa=refuse(standby-unavailable)",
				decide: "orders=refuse(vpn-not-up)",
				logs:   []string{"INFO " + MsgKeptEnd + "|site=a|node=a1"},
				nologs: []string{"ERROR " + MsgConflict}},
		)
		if s, _ := f.store.Snapshot().Site("a"); !s.Inconclusive || len(s.InconclusiveNodes) != 1 || s.InconclusiveNodes[0] != "a1" {
			t.Errorf("mark %v %v, want inconclusive with a1 running", s.Inconclusive, s.InconclusiveNodes)
		}
		f.run(
			// a2's VPN list reads Up: served. a1 left ACTIVE unread, not as
			// the target: no hold.
			step{at: 9, in: "a1=timeout a2=A/Up,Standby", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby @orders=A/B orders=dial(a2) orders.as=refuse(standby-unavailable)",
				decide: "orders=dial(a2)"},
		)
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s, want none: a1 is not the target", got)
		}
		// When a2's VPN list never answered, a2 has no reading: the value is
		// none and the refusal carries signal-lost (R21 rule 3).
		g := newFixture(t, dr22Settings())
		g.steady("a1=A/Up,Standby a2=N/timeout b1=A/Standby,Up b2=N/Down,Down")
		g.run(
			step{at: 3, in: "a2=A/timeout", want: "A=Resolved(a1) @orders.val=Up/Standby orders=dial(a1)"},
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost) @audit.val=none/Up @audit=B/- audit=dial(b1)",
				decide: "orders=refuse(signal-lost)"},
		)
	})
	t.Run("b: the old target is back before its VPN list answers", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a2=A/Up,Standby", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) @orders.val=Up/Standby orders=dial(a1)"},
			// a2 is confirmed while a1's answers are running: Resolved(a2), on
			// its own Up. a1 is no longer the resolved node, so its kept
			// readings end for good (R29).
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby @orders=A/B orders=dial(a2)",
				decide: "orders=dial(a2)",
				logs:   []string{"INFO " + MsgKeptEnd + "|site=a|node=a1"}},
			// a2's request fails at once and a1 answers A again: rule 2 goes
			// back to a1. Its VPN list request timed out and its kept Up
			// ended at 6: the value is none until the list answers.
			step{at: 9, in: "a1=A/timeout a2=connect", want: "a1=ACTIVE a2=ACTIVE* A=Resolved(a1) A.prev=a1 A.ep=- @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost) @audit.val=none/Up @audit=B/- audit=dial(b1)",
				decide: "orders=refuse(signal-lost)",
				nologs: []string{"ERROR " + MsgConflict, "INFO " + MsgKeptStart + "|node=a1"}},
			step{at: 12, in: "a1=A/Up,Standby", want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) @orders.val=Up/Standby @orders=A/B orders=dial(a1) orders.as=refuse(standby-unavailable)",
				decide: "orders=dial(a1)"},
		)
		// a2 left ACTIVE unread while a1 was the target: no hold (R14, E62).
		if got := holdStartOf(f, "a2"); got != "-" {
			t.Errorf("a2's hold start %s, want none: a2 is not the target", got)
		}
		// When a1's VPN list answers in the round at 6 and only its P1 is
		// pending, the reading is current there: it is not ended at 6 and is
		// kept from 9, until 6 + 21 (R29), so nothing is refused.
		g := dr22(t)
		g.run(
			step{at: 3, in: "a2=A/Up,Standby"},
			step{at: 6, in: "a1=pending/Up,Standby", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)",
				nologs: []string{"INFO " + MsgKeptEnd}},
			step{at: 9, in: "a1=A/timeout a2=connect", want: "a1=ACTIVE a2=ACTIVE* A=Resolved(a1) @orders.val=Up~27/Standby @orders=A/B orders=dial(a1,27)",
				decide: "orders=dial(a1,27)"},
		)
	})
}
