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
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE @orders.val=Up~24/Standby orders=dial(a1,24)"},
			step{at: 6, in: "a1=timeout", want: "a1=ACTIVE* @orders.val=Up~24/Standby orders=dial(a1,24)"},
		)
		return f
	}
	t.Run("nobody promotes, then P after 24", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24) @orders.val=Up~24/Standby orders=held(a1,24)"},
			step{at: 21, in: "a1=timeout", want: "orders=held(a1,24)"},
			step{at: 24, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 24, in: "a1=pending", want: "A=Unresolved(signal-lost) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
			step{at: 27, in: "a1=timeout", want: "orders=refuse(signal-lost)"},
			// P = 28: B reads Up; served from the round after P.
			step{at: 30, in: "a1=pending b1=A/Up,Up", want: "@orders.val=none/Up @orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("P = 10", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24) orders=held(a1,24)"},
			// Up kept / Up: conflict, site A held until 27; the route's
			// deadline is the earlier end of a1's hold and kept reading.
			step{at: 12, in: "a1=timeout b1=A/Up,Up", want: "@orders.val=Up~24/Up @orders=held(A/B,27) orders=held(a1,24)",
				logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=a"}},
			step{at: 21, in: "a1=pending", want: "orders=held(a1,24)"},
			step{at: 24, clock: true, decide: "orders=refuse(signal-lost)"},
			// The round at 24 ends a1's reading and the conflict with it.
			step{at: 24, in: "a1=timeout", lag: 2, want: "A=Unresolved(signal-lost) @orders.val=none/Up @orders=B/- orders=dial(b1)",
				decide: "orders=dial(b1)"},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
			t.Errorf("WARN logged %d times, the conflict deadline never came", n)
		}
	})
	t.Run("B's Up seen in the round at 9: a tie", func(t *testing.T) {
		f := lost(t)
		f.run(
			// The conflict deadline is 24, as the end of the hold and of the
			// kept reading: the tie gives the conflict reason (R24).
			step{at: 9, in: "a1=pending b1=A/Up,Up", want: "A=Held(a1,24) @orders=held(A/B,24) orders=held(a1,24,dr-conflict)"},
			step{at: 24, clock: true, decide: "orders=refuse(dr-conflict)"},
			step{at: 24, in: "a1=timeout", want: "@orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("the conflict deadline comes first", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			step{at: 6, in: "a1=timeout b1=A/Up,Up", want: "@orders=held(A/B,21) orders=held(a1,21,dr-conflict)"},
			step{at: 9, in: "a1=pending", want: "A=Held(a1,24) orders=held(a1,21,dr-conflict)"},
			step{at: 21, clock: true, decide: "orders=refuse(dr-conflict)"},
			step{at: 21, in: "a1=timeout", want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)",
				logs: []string{"WARN " + MsgConflictRefuse + "|vpn=orders"}},
			step{at: 24, in: "a1=pending", want: "@orders=B/- orders=dial(b1)"},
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
		// Confirmed, VPN not Up yet: not-up.
		step{at: 6, want: "a1=ACTIVE @orders.val=not-up/Up @orders=B/- orders=dial(b1)"},
		// Up at both: the declaration; b1 served before it, so B is held.
		step{at: 9, in: "a1=A/Up,Standby", want: "@orders.val=Up/Up @orders=held(B/-,24) orders=held(b1,24,dr-conflict)",
			logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=b|deadline="}},
		step{at: 21, want: "orders=held(b1,24,dr-conflict)", nologs: []string{"ERROR", "WARN"}},
		step{at: 24, clock: true, decide: "orders=refuse(dr-conflict)"},
		step{at: 24, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)", logs: []string{"WARN " + MsgConflictRefuse}},
		step{at: 27, want: "orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
	)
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
		f.run(step{at: 3, in: "b1=A/parse", want: "@orders.val=Up/Standby~24 @orders=A/B orders=dial(a1)"})
	})
}

func TestSC39VPNNotReplicatedConfiguredAsReplicated(t *testing.T) {
	t.Run("from a start", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Up,Standby b1=A/Up,Up", want: "orders=refuse(starting)"},
			// Nothing was served before, so nothing is held.
			step{at: 3, want: "@orders=refuse(dr-conflict) @orders.ep=3-18:- orders=refuse(starting)",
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
	t.Run("served while one site did not read Up", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady("a1=A/Up,Standby b1=connect")
		f.run(
			step{at: 1, clock: true, want: "@orders=A/- orders=dial(a1)"},
			step{at: 3, in: "b1=A/Up,Up", want: "b1=UNKNOWN orders=dial(a1)"},
			// The served site is held for `hold` when both read Up.
			step{at: 6, want: "@orders=held(A/-,21) orders=held(a1,21,dr-conflict)"},
			step{at: 21, want: "@orders=refuse(dr-conflict) orders=refuse(dr-conflict)"},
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
			step{at: 3, in: "a1=connect", want: "a1=ACTIVE* @orders.val=Up~24/Standby orders=dial(a1,24) audit=dial(b1)"},
			step{at: 6, want: "a1=ACTIVE* orders=dial(a1,24)"},
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,24) @orders.val=Up~24/Standby orders=held(a1,24)",
				logs: []string{"INFO " + MsgHoldStart}},
			step{at: 21, want: "orders=held(a1,24) audit=dial(b1)"},
			step{at: 24, want: "A=Unresolved(signal-lost) @orders.val=none/Standby @orders=refuse(signal-lost) " +
				"orders=refuse(signal-lost) @audit=B/- audit=dial(b1)", logs: []string{"INFO " + MsgKeptEnd}},
			// SEMP readable again: confirmed 3 to 6 s later.
			step{at: 27, in: "a1=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 30, want: "orders=dial(a1)"},
		)
	})
	t.Run("a slow VPN list before the fault", func(t *testing.T) {
		// The list alternated pending and answer: the last current round
		// is the one at -3, so a1's readings end at 21 (R29, TM11).
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: -9, in: steadyDR11}, step{at: -6, in: "a1=A/pending"},
			step{at: -3, in: "a1=A/Up,Standby"}, step{at: 0, in: "a1=A/pending", want: "@orders.val=Up~21/Standby orders=dial(a1,21)"},
			step{at: 3, in: "a1=connect"}, step{at: 6},
			step{at: 9, want: "A=Held(a1,24) @orders.val=Up~21/Standby orders=held(a1,21)"},
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, want: "A=Held(a1,24) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
		)
	})
}

func TestSC42SempLostOnStandbySiteNode(t *testing.T) {
	t.Run("orders stays on site A", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=connect", want: "@orders.val=Up/Standby~24 @orders=A/B orders=dial(a1) orders.sa=dial(b1,24) audit=dial(b1,24)"},
			step{at: 6},
			step{at: 9, want: "B=Held(b1,24) orders=dial(a1) orders.sa=held(b1,24) audit=held(b1,24)"},
			// B's Standby ends: Up at exactly one site either way.
			step{at: 24, want: "B=Unresolved(signal-lost) @orders.val=Up/none @orders=A/- orders=dial(a1) " +
				"orders.sa=refuse(standby-unavailable) audit=refuse(signal-lost)"},
		)
	})
	t.Run("a controlled switchover is not seen", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=connect"}, step{at: 6}, step{at: 9},
			// A set standby, B set active: Standby / Standby kept.
			step{at: 12, in: "a1=A/Standby,Standby", want: "@orders.val=Standby/Standby~24 @orders=refuse(none-active) orders=refuse(none-active)"},
			step{at: 24, want: "@orders.val=Standby/none @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
		)
	})
}

func TestSC43SempLostOnBothSitesNodes(t *testing.T) {
	f := dr11(t)
	f.run(
		step{at: 3, in: "a1=connect b1=connect", logs: []string{"ERROR " + MsgOutage}},
		step{at: 6},
		step{at: 9, want: "A=Held(a1,24) B=Held(b1,24) orders=held(a1,24) audit=held(b1,24)"},
		step{at: 21, want: "orders=held(a1,24)"},
		step{at: 24, want: "orders=refuse(signal-lost) audit=refuse(signal-lost) orders.sa=refuse(signal-lost)"},
		step{at: 27, in: steadyDR11, want: "orders=refuse(signal-lost)", logs: []string{"INFO " + MsgOutageEnd}},
		step{at: 30, want: "orders=dial(a1) audit=dial(b1)"},
	)
}

func TestSC44ControlledHAFailoverOnActiveSite(t *testing.T) {
	t.Run("a1 reads Down from the release", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=N/Down,Down", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) @orders.val=not-up/Standby orders=refuse(vpn-not-up)"},
			step{at: 6, in: "a2=A/Up,Standby", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) @orders.val=not-up/Standby orders=refuse(vpn-not-up)"},
			step{at: 9, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2) orders.as=dial(a1)"},
		)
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
			step{at: 3, in: "a1=pending", want: "orders=dial(a1,24)"},
			step{at: 6, in: "a1=timeout", want: "a1=ACTIVE* orders=dial(a1,24)"},
			// a1's Up is kept while a1 is the resolved node.
			step{at: 9, in: "a1=pending", want: "A=Held(a1,24) @orders.val=Up~24/Standby orders=held(a1,24)"},
		)
		return f
	}
	t.Run("a2 confirmed within the hold", func(t *testing.T) {
		f := crash(t)
		f.run(
			step{at: 12, in: "a1=timeout a2=A/Up,Standby", want: "a2=NOT_ACTIVE A=Held(a1,24) orders=held(a1,24)"},
			// From its confirmation a2's own reading is used.
			step{at: 15, in: "a1=pending", want: "a2=ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)"},
		)
	})
	t.Run("a2 not confirmed by the end of the hold", func(t *testing.T) {
		f := crash(t)
		f.run(
			step{at: 21, in: "a1=timeout", want: "orders=held(a1,24)"},
			step{at: 24, in: "a1=pending", want: "A=Unresolved(signal-lost) orders=refuse(signal-lost)"},
			step{at: 27, in: "a1=timeout a2=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 30, in: "a1=pending", want: "A=Resolved(a2) orders=dial(a2)"},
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
		step{at: 6, in: "b2=A/Standby,Up", want: "orders=dial(a1) orders.sa=refuse(standby-unavailable)"},
		step{at: 9, want: "B=Resolved(b2) B.sb=b1 @orders=A/B orders=dial(a1) orders.sa=dial(b2) orders.ss=dial(b1) audit=dial(b2)"},
	)
}

func TestSC47HAFailoverAndDRSwitchTogether(t *testing.T) {
	t.Run("a1 dies and B is promoted while a1 is held, then A returns still active", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
			step{at: 9, in: "a1=pending", want: "A=Held(a1,24) orders=held(a1,24)"},
			step{at: 12, in: "a1=timeout b1=A/Up,Up", want: "@orders=held(A/B,27) orders=held(a1,24)"},
			step{at: 21, want: "orders=held(a1,24)"},
			step{at: 24, want: "A=Unresolved(signal-lost) @orders=B/- orders=dial(b1) @orders.open=true"},
			step{at: 27}, step{at: 30}, step{at: 33, want: "@orders.open=true"},
			// No round has seen the conflict since 21, for `hold`.
			step{at: 36, want: "@orders.open=false orders=dial(b1)", logs: []string{"INFO " + MsgEpisodeClosed + "|vpn=orders"}},
			// A returns still active: SC35, a new conflict that holds B.
			step{at: 39, in: "a1=A/Up,Standby", want: "a1=UNKNOWN orders=dial(b1)"},
			step{at: 42, want: "a1=ACTIVE @orders=held(B/-,57) orders=held(b1,57,dr-conflict)"},
			step{at: 57, want: "orders=refuse(dr-conflict)"},
		)
	})
	t.Run("A set standby and B active while B's own HA failover runs", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// B's resolved node does not read Up.
			step{at: 3, in: "a1=A/Standby,Standby b1=N/Down,Down", want: "b1=ACTIVE* @orders.val=Standby/not-up orders=refuse(vpn-not-up)"},
			step{at: 6, in: "b2=A/Up,Up", want: "orders=refuse(vpn-not-up)"},
			step{at: 9, want: "B=Resolved(b2) @orders=B/A orders=dial(b2)"},
		)
	})
	t.Run("B unresolved meanwhile", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=A/Standby,Standby b1=N/Down,Down"}, step{at: 6},
			// B's reason.
			step{at: 9, want: "B=Unresolved(none-active) @orders=refuse(none-active) orders=refuse(none-active)"},
		)
	})
}

func TestSC48SempLostOnHAActiveNodeOfActiveSite(t *testing.T) {
	t.Run("no HA event", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6},
			step{at: 9, want: "A=Held(a1,24) a2=NOT_ACTIVE orders=held(a1,24)"},
			// a2's reading is not used for routing (R19).
			step{at: 24, want: "A=Unresolved(signal-lost) @orders.val=none/Standby orders=refuse(signal-lost)"},
			step{at: 27, in: "a1=A/Up,Standby", want: "orders=refuse(signal-lost)"},
			step{at: 30, want: "orders=dial(a1)"},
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
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9},
			step{at: 12, in: "a2=A/Up,Standby", want: "orders=held(a1,24)"},
			step{at: 15, want: "A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)"},
		)
	})
}

func TestSC49SempLostOnBothNodesOfOneSite(t *testing.T) {
	f := dr22(t)
	f.run(
		step{at: 3, in: "a1=connect a2=connect", nologs: []string{"ERROR"}}, step{at: 6},
		step{at: 9, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,24) orders=held(a1,24) audit=dial(b1)"},
		step{at: 24, want: "A=Unresolved(signal-lost) orders=refuse(signal-lost) @audit=B/- audit=dial(b1)"},
	)
}

func TestSC50NoHAActiveNodeAtSite(t *testing.T) {
	t.Run("both nodes read N", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=N/Up,Standby", want: "a1=ACTIVE* orders=dial(a1)"},
			step{at: 6, in: "a1=N/Down,Down", want: "a1=ACTIVE* orders=refuse(vpn-not-up)"},
			step{at: 9, want: "A=Unresolved(none-active) @orders.val=none/Standby @orders=refuse(none-active) " +
				"orders=refuse(none-active) audit=dial(b1)"},
		)
	})
	t.Run("both nodes silent", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=timeout a2=timeout"}, step{at: 6},
			step{at: 9, want: "A=Held(a1,24) orders=held(a1,24)"},
			step{at: 24, want: "orders=refuse(signal-lost) audit=dial(b1)"},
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
			step{at: 6}, step{at: 9, want: "A=Held(a1,24) orders=held(a1,24)"},
			step{at: 24, want: "@orders.val=none/Standby orders=refuse(signal-lost) audit=dial(b1)"},
		)
	})
	t.Run("a promotion while A is held", func(t *testing.T) {
		f := cut(t)
		f.run(
			step{at: 6}, step{at: 9},
			// A, the site served before, is held.
			step{at: 12, in: "b1=A/Up,Up", want: "@orders=held(A/B,27) orders=held(a1,24)"},
			step{at: 24, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 24, want: "@orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("the conflict deadline comes first", func(t *testing.T) {
		f := cut(t)
		f.run(
			step{at: 6, in: "b1=A/Up,Up", want: "@orders=held(A/B,21) orders=held(a1,21,dr-conflict)"},
			step{at: 21, want: "orders=refuse(dr-conflict)"},
			step{at: 24, want: "orders=dial(b1)"},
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
			step{at: 3, in: "b1=pending"}, step{at: 6, in: "b1=timeout"},
			step{at: 9, in: "b1=pending", want: "B=Held(b1,24) audit=held(b1,24)"},
		)
		return f
	}
	t.Run("promoted after the hold", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 24, in: "b1=timeout", want: "audit=refuse(signal-lost)"},
			step{at: 27, in: "a1=A/Up,Up b1=pending", want: "@audit=A/- audit=dial(a1) audit.as=dial(a2)"},
		)
	})
	t.Run("promoted while b1 is held", func(t *testing.T) {
		f := lost(t)
		f.run(
			step{at: 12, in: "a1=A/Up,Up b1=timeout", want: "@audit=held(B/A,27) audit=held(b1,24)"},
			step{at: 24, clock: true, decide: "audit=refuse(signal-lost)"},
			step{at: 24, in: "b1=pending", want: "@audit=A/- audit=dial(a1) audit.as=dial(a2)"},
		)
	})
}
