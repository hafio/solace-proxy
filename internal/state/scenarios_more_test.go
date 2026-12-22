package state

import (
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// The scenarios of docs/plan/scenarios.md 4.5 to 4.9: several replicas,
// standby routes, the added scenarios, the conflict hold and positive
// confirmation.

// conflictSC12 is the conflict of SC12 on fast SEMP: a2 claims activity at 0,
// the conflict is declared at 6 and a1 is held until 21.
func conflictSC12(t *testing.T) *fixture {
	t.Helper()
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a2=A"},
		// The ERROR of the declaration names the held a1 and the deadline 21.
		step{at: 6, want: "A=Held(a1,21,ha-conflict) A.ep=6-21:a1 main=held(a1,21,ha-conflict)",
			logs: []string{"ERROR " + MsgConflict + "|held=a1|deadline=" + f.logTime(21)}},
	)
	return f
}

func TestSC54TwoReplicasDisagreeDuringFailover(t *testing.T) {
	t.Run("failover", func(t *testing.T) {
		// a1 releases at 0 and a2 takes over at 4 (SC4). Replica X polls at
		// 3, 6, 9; replica Y 1.5 s earlier.
		x, y := haSteady(t), ha(t)
		y.run(step{at: -10.5, in: "a1=A a2=N"}, step{at: -7.5}, step{at: -4.5}, step{at: -1.5})
		y.run(step{at: 1.5, in: "a1=N"}, step{at: 4.5, in: "a2=A"}, step{at: 7.5, want: "A=Resolved(a2) main=dial(a2)"})
		x.run(step{at: 3, in: "a1=N"}, step{at: 6, in: "a2=A", want: "A=Unresolved(none-active) main=refuse(none-active)"})
		// Between 7.5 and 9 the replicas differ; from 9 they agree.
		x.run(step{at: 8, clock: true, decide: "main=refuse(none-active)"})
		y.run(step{at: 8, clock: true, decide: "main=dial(a2)"})
		x.run(step{at: 9, want: "A=Resolved(a2) main=dial(a2)"})
	})
	t.Run("conflict", func(t *testing.T) {
		// Each replica declares the conflict in its own round, so their
		// deadlines are up to one interval apart (TM12 per replica).
		x, y := haSteady(t), ha(t)
		y.run(step{at: -10.5, in: "a1=A a2=N"}, step{at: -7.5}, step{at: -4.5}, step{at: -1.5})
		y.run(step{at: 1.5, in: "a2=A"}, step{at: 4.5, want: "A=Held(a1,19.5,ha-conflict)"})
		x.run(step{at: 3, in: "a2=A"}, step{at: 6, want: "A=Held(a1,21,ha-conflict)"})
		y.run(step{at: 16.5}, step{at: 20, clock: true, decide: "main=refuse(ha-conflict)"})
		x.run(step{at: 18}, step{at: 20, clock: true, decide: "main=held(a1,21,ha-conflict)"})
	})
}

func TestSC55OneReplicasSempPathBroken(t *testing.T) {
	// Replica Y: its SEMP path breaks at 0 while the brokers enter the
	// conflict of SC12, which replica X sees and holds (TestSC12).
	broken := func(t *testing.T) *fixture {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=connect", logs: []string{"ERROR " + MsgOutage}},
			step{at: 6, want: "A=Held(a1,21) main=held(a1,21)"},
		)
		return f
	}
	t.Run("the path returns after Y's own hold", func(t *testing.T) {
		f := broken(t)
		f.run(
			step{at: 21, want: "main=refuse(signal-lost)"},
			step{at: 24, in: "a1=A a2=A", want: "main=refuse(signal-lost)"},
			// Y's last result was a refusal: nothing to hold.
			step{at: 27, want: "A=Unresolved(ha-conflict) A.ep=27-42:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=\"" + HeldNone + "\""}},
		)
	})
	t.Run("the path returns while Y still holds", func(t *testing.T) {
		f := broken(t)
		f.run(
			step{at: 9, in: "a1=A a2=A", want: "A=Held(a1,21)"},
			// Y's last result was a dial: it holds the same target as X,
			// from its own declaration.
			step{at: 12, want: "A=Held(a1,27,ha-conflict) main=held(a1,27,ha-conflict)"},
		)
	})
}

func TestSC56ActiveStandbyRoute(t *testing.T) {
	t.Run("ha steady, and an HA conflict held", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A", want: "mgmt=dial(a2)"},
			// An HA conflict round has no standby node.
			step{at: 6, want: "A=Held(a1,21,ha-conflict) mgmt=refuse(standby-unavailable)"},
			step{at: 21, want: "mgmt=refuse(ha-conflict)"},
		)
	})
	t.Run("a2 down, and a2's SEMP unreadable", func(t *testing.T) {
		for _, class := range []string{"timeout", "connect"} {
			f := haSteady(t)
			f.run(
				step{at: 3, in: "a2=" + class, want: "mgmt=dial(a2)"},
				step{at: 6, want: "a2=UNKNOWN mgmt=refuse(standby-unavailable)"},
			)
		}
	})
	t.Run("controlled failover", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// a2 while a1 is the suspect target (one round).
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1) mgmt=dial(a2)"},
			// none-active while no node is confirmed.
			step{at: 6, in: "a2=A", want: "A=Unresolved(none-active) mgmt=refuse(none-active)"},
			step{at: 9, want: "A=Resolved(a2) A.sb=a1 mgmt=dial(a1)"},
		)
	})
	t.Run("controlled failover, a2 confirmed while a1 is still ACTIVE*", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// a2's first A comes in a round in which a1 still answers A.
			step{at: 3, in: "a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1) mgmt=dial(a2)"},
			step{at: 6, in: "a1=N", want: "a1=ACTIVE* a2=ACTIVE A=Resolved(a2) A.sb=- mgmt=refuse(standby-unavailable)"},
			step{at: 9, want: "a1=NOT_ACTIVE A.sb=a1 mgmt=dial(a1)"},
		)
	})
	t.Run("dr: no active site", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, want: "orders.as=dial(a2)"},
			step{at: 6, in: "a1=A/Standby,Standby", want: "orders.as=refuse(none-active)"},
		)
	})
	t.Run("dr: a DR conflict held, then dr-conflict", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// The held picture: a2 as before, until the deadline.
			step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18) orders.as=held(a2,18,dr-conflict)"},
			step{at: 18, want: "orders.as=refuse(dr-conflict)"},
		)
	})
}

func TestSC57StandbyActiveRoute(t *testing.T) {
	t.Run("steady", func(t *testing.T) {
		f := dr22(t)
		f.run(step{at: 3, want: "orders.sa=dial(b1) orders.ss=dial(b2)"})
	})
	t.Run("SEMP lost at B", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// B's Standby is kept until 21.
			step{at: 3, in: "b1=connect b2=connect", want: "orders.sa=dial(b1,21) orders.ss=dial(b2,21)"},
			step{at: 6, want: "B=Held(b1,21) orders.sa=held(b1,21) orders.ss=refuse(standby-unavailable)"},
			// The active site stays served.
			step{at: 21, want: "@orders=A/- orders=dial(a1) orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"},
		)
	})
	t.Run("a DR conflict hold", func(t *testing.T) {
		f := dr22(t)
		f.run(
			// The held picture keeps B as the standby site.
			step{at: 3, in: "b1=A/Up,Up", want: "orders.sa=held(b1,18,dr-conflict) orders.ss=held(b2,18,dr-conflict)"},
			step{at: 15, want: "orders.sa=held(b1,18,dr-conflict)"},
			step{at: 18, clock: true, decide: "orders.sa=refuse(dr-conflict)"},
			step{at: 18, want: "orders.sa=refuse(dr-conflict) orders.ss=refuse(dr-conflict)"},
		)
	})
	t.Run("an HA conflict at B", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "b2=A/Down,Down"},
			step{at: 6, want: "B=Held(b1,21,ha-conflict) orders=dial(a1) orders.sa=held(b1,21,ha-conflict) orders.ss=refuse(standby-unavailable)"},
			// No node of B reads orders Up, so there is no standby site; the
			// active site stays served.
			step{at: 21, want: "B=Unresolved(ha-conflict) @orders=A/- orders=dial(a1) orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"},
		)
	})
}

func TestSC58ReplicationBridgeDown(t *testing.T) {
	// The proxy reads neither the bridge nor the replication form:
	// local-status still reads Up / Standby, as in SC31.
	f := dr11(t)
	f.run(step{at: 3, want: "@orders=A/B orders=dial(a1) audit=dial(b1)"})
}

func TestSC59HAMateLinkDown(t *testing.T) {
	t.Run("the standby stays not active", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, want: steadyHA}, step{at: 6, want: steadyHA})
	})
	t.Run("both nodes read Local Active", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A", want: "A=Resolved(a1)"},
			step{at: 6, want: "A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			step{at: 18, want: "main=held(a1,21,ha-conflict)"},
			step{at: 21, want: "main=refuse(ha-conflict)"},
		)
	})
}

func TestSC60VPNMissingFromReply(t *testing.T) {
	t.Run("missing at the serving site", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/-,Standby", want: "@orders=refuse(vpn-not-up) orders=refuse(vpn-not-up) @orders.absent=false",
			nologs: []string{"ERROR"}})
	})
	t.Run("missing at every site, from the start", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		absent := "ERROR " + MsgVPNAbsent + "|vpn=orders"
		f.run(
			// No site has a resolved node yet: not judged (E23).
			step{at: 0, in: "a1=A/-,Standby b1=A/-,Up", want: "@orders.absent=false", nologs: []string{absent}},
			step{at: 3, want: "@orders.absent=true @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up) @audit.absent=false",
				logs: []string{absent}},
			// Rate-limited; the proxy keeps running.
			step{at: 6, want: "orders=refuse(vpn-not-up) audit=dial(b1)", nologs: []string{absent}},
			// A round without a complete list from every site keeps the state.
			step{at: 9, in: "b1=A/timeout", want: "@orders.absent=true", nologs: []string{absent}},
			step{at: 12, in: "b1=A/-,Up", nologs: []string{absent}},
			step{at: 33, want: "@orders.absent=true", logs: []string{absent}},
		)
		if got := f.gauge(model.GaugeVPNAbsent, "orders"); got != 1 {
			t.Errorf("vpn_absent = %v, want 1", got)
		}
		f.run(step{at: 36, in: steadyDR11, want: "@orders.absent=false orders=dial(a1)", logs: []string{"INFO " + MsgVPNAbsentEnd}})
		if got := f.gauge(model.GaugeVPNAbsent, "orders"); got != 0 {
			t.Errorf("vpn_absent = %v, want 0", got)
		}
	})
}

func TestSC61VPNListFailsWhileP1Answers(t *testing.T) {
	t.Run("the list stops answering", func(t *testing.T) {
		f := dr11(t)
		f.run(
			// The node stays confirmed by P1; its readings are kept.
			step{at: 3, in: "a1=A/timeout", want: "a1=ACTIVE A=Resolved(a1) @orders.val=Up~21/Standby orders=dial(a1,21)",
				logs: []string{"INFO " + MsgKeptStart}},
			step{at: 18, want: "orders=dial(a1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 21, want: "A=Resolved(a1) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)",
				logs: []string{"INFO " + MsgKeptEnd}},
			// Until the list answers again.
			step{at: 24, in: "a1=A/Up,Standby", want: "@orders.val=Up/Standby orders=dial(a1)"},
		)
	})
	t.Run("a slow list before", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: -9, in: steadyDR11}, step{at: -6, in: "a1=A/pending"},
			step{at: -3, in: "a1=A/Up,Standby"}, step{at: 0, in: "a1=A/pending"},
			// The list had no answer in its last round before the fault: the
			// readings end one interval earlier (TM11).
			step{at: 3, in: "a1=A/timeout", want: "@orders.val=Up~18/Standby orders=dial(a1,18)"},
			step{at: 15, want: "orders=dial(a1,18)"},
			step{at: 18, want: "@orders.val=none/Standby orders=refuse(signal-lost)"},
		)
	})
	t.Run("a list that stops before its last page", func(t *testing.T) {
		// A failure for all its VPNs (R4): both readings are kept.
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/parse", want: "@orders.val=Up~21/Standby @audit.val=Standby~21/Up"})
	})
	t.Run("the mirror case: P1 fails while the list answers", func(t *testing.T) {
		// Held, then signal-lost (SC15, SC41). The readings stay current, so
		// no slot has a kept reading to end with: every slot of the VPN, the
		// standby-site slots included, rests on the hold of the active site,
		// since from 21 the VPN has no active site (R21 rule 3, R24).
		const refused = "orders=refuse(signal-lost) orders.as=refuse(signal-lost) orders.sa=refuse(signal-lost) orders.ss=refuse(signal-lost)"
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=connect/Up,Standby", want: "a1=ACTIVE* @orders.val=Up/Standby orders=dial(a1) orders.sa=dial(b1) orders.ss=dial(b2)"},
			step{at: 6, want: "a1=UNKNOWN A=Held(a1,21) @orders.val=Up/Standby @orders=A/B " +
				"orders=held(a1,21) orders.as=held(a2,21) orders.sa=held(b1,21) orders.ss=held(b2,21)"},
			step{at: 18, want: "orders=held(a1,21) orders.sa=held(b1,21) orders.ss=held(b2,21)"},
			step{at: 21, clock: true, decide: refused},
			step{at: 21, want: "A=Unresolved(signal-lost) @orders.val=none/Standby @orders=refuse(signal-lost) " + refused},
		)
	})
}

func TestSC62PlannedMaintenanceOfHAPair(t *testing.T) {
	f := haSteady(t)
	f.run(
		// Step 1: restart the standby a2.
		step{at: 3, in: "a2=connect"},
		step{at: 6, want: "a2=UNKNOWN main=dial(a1) mgmt=refuse(standby-unavailable)"},
		step{at: 9, in: "a2=N", want: "a2=NOT_ACTIVE main=dial(a1) mgmt=dial(a2)"},
		// Step 2: switch activity from a1 to a2 (SC4): rejected at a1, then
		// none-active until a2 is confirmed.
		step{at: 12, in: "a1=N", want: "main=dial(a1)"}, step{at: 15, in: "a2=A", want: "main=refuse(none-active)"},
		step{at: 18, want: "A=Resolved(a2) main=dial(a2) mgmt=dial(a1)"},
		// Step 3: restart the former active a1.
		step{at: 21, in: "a1=connect"},
		step{at: 24, want: "a1=UNKNOWN main=dial(a2) mgmt=refuse(standby-unavailable)"},
		step{at: 27, in: "a1=N", want: "main=dial(a2) mgmt=dial(a1)"},
	)
}

func TestSC63OverlapThatClearsInsideTheHold(t *testing.T) {
	t.Run("dr", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18) orders=held(a1,18,dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|vpn=orders|held=a"}},
			step{at: 6, want: "orders=held(a1,18,dr-conflict)"}, step{at: 9, want: "orders=held(a1,18,dr-conflict)"},
			// A set to standby at 10: site B; the episode stays open.
			step{at: 12, in: "a1=A/Standby,Standby", want: "@orders=B/A @orders.open=true orders=dial(b1)"},
			step{at: 15, want: "@orders.open=true"}, step{at: 18, want: "@orders.open=true orders=dial(b1)"},
			step{at: 21, want: "@orders.open=true"},
			// No round has seen the conflict since 9, for `hold` and five
			// rounds.
			step{at: 24, want: "@orders.open=false orders=dial(b1)", logs: []string{"INFO " + MsgEpisodeClosed}},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
			t.Errorf("a refusal was logged: the overlap ended inside the hold")
		}
	})
	t.Run("ha", func(t *testing.T) {
		f := conflictSC12(t)
		// a1 reports N within the hold: the site resolves to a2 at once.
		f.run(step{at: 9, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a2) main=dial(a2)"})
	})
}

func TestSC64ConflictThatComesAndGoes(t *testing.T) {
	// a2 claims at 0, reports N at 9 and 12.
	gone := func(t *testing.T) *fixture {
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a2=N", want: "a2=ACTIVE* A=Resolved(a1) A.open=true main=dial(a1)"},
			step{at: 12, want: "a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
		)
		return f
	}
	t.Run("one hold per episode", func(t *testing.T) {
		f := gone(t)
		f.run(
			step{at: 15, in: "a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)", nologs: []string{"ERROR", "WARN"}},
			// The conflict returns in the same episode and keeps its deadline;
			// the ERROR of the return names a1 and the deadline 21 again.
			step{at: 18, want: "a2=ACTIVE A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)",
				logs: []string{"ERROR " + MsgConflictReturn + "|held=a1|deadline=" + f.logTime(21)}},
			step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", logs: []string{"WARN " + MsgConflictRefuse}},
			step{at: 24, want: "main=refuse(ha-conflict)", nologs: []string{"ERROR", "WARN"}},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 1 {
			t.Errorf("%d WARN lines, want one per episode", n)
		}
	})
	t.Run("a2 stays N: the episode closes at 21", func(t *testing.T) {
		f := gone(t)
		f.run(
			step{at: 15, want: "a2=NOT_ACTIVE A.open=true"}, step{at: 18, want: "A.open=true"},
			step{at: 21, want: "A.open=false A=Resolved(a1)", logs: []string{"INFO " + MsgEpisodeClosed + "|site=a"}},
		)
	})
	t.Run("a normal failover in the tail of the episode", func(t *testing.T) {
		f := gone(t)
		f.run(
			step{at: 15, in: "a1=pending", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			// a1 has no latest A: no conflict. The run ended at 9, so its
			// kept claim no longer counts: the hold of R14, until 33.
			step{at: 18, in: "a1=timeout a2=A", want: "a1=UNKNOWN a2=NOT_ACTIVE A=Held(a1,33) main=held(a1,33)"},
			step{at: 21, want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.open=false main=dial(a2)"},
		)
		if n := f.countLogs("ERROR"); n != 1 {
			t.Errorf("%d ERROR lines, want only the declaration at 6", n)
		}
	})
	t.Run("a takeover while a2 is still ACTIVE", func(t *testing.T) {
		// a2 reports N at 9 only; a1 crashes after its last A at 9 and a2
		// takes over at 10.
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a2=N", want: "a2=ACTIVE* A=Resolved(a1) A.open=true main=dial(a1)"},
			// a1's pending round gives no fresh answer: inconclusive, no
			// conflict. a2's fresh A is resolved at once (H40).
			step{at: 12, in: "a1=pending a2=A", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)", nologs: []string{"ERROR"}},
			// a1 is not the target when it leaves ACTIVE: no hold.
			step{at: 15, in: "a1=timeout", want: "a1=UNKNOWN A=Resolved(a2) main=dial(a2)",
				nologs: []string{"ERROR", "INFO " + MsgHoldStart}},
			step{at: 18, want: "A=Resolved(a2) A.open=true"},
			// The inconclusive round counts as a round without the conflict:
			// the episode, last conflict round 6, closes at 21.
			step{at: 21, want: "a1=UNKNOWN A=Resolved(a2) A.open=false"},
		)
	})
	t.Run("a quick failback with no conflict before", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1)"},
			// a1 has left ACTIVE by its second N: no round has two ACTIVE
			// nodes and none is inconclusive.
			step{at: 6, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			step{at: 9, in: "a1=A a2=pending", want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			step{at: 12, in: "a2=timeout", want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.open=false main=dial(a1)"},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none: no episode opens", n)
		}
	})
	t.Run("a quick failback with a fall of 3", func(t *testing.T) {
		// fall: 3 is set here, not the default: a1 is still ACTIVE* at 6 and
		// its A at 9 resets the fall run, so the round at 9 is inconclusive.
		f := haSteadyFall(t, 3)
		f.run(
			step{at: 3, in: "a1=N a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 6, want: "a1=ACTIVE* a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// a1 answers A again while a2's answer is running: a1 is the one
			// fresh answerer and is resolved (H40).
			step{at: 9, in: "a1=A a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 12, in: "a2=timeout", want: "a2=ACTIVE* A=Resolved(a1) A.open=false main=dial(a1)"},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none: no episode opens", n)
		}
	})
	t.Run("the same for a VPN", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18)"},
			step{at: 6, in: "b1=A/Standby,Up", want: "@orders=A/B @orders.open=true"},
			// Up at both again before the episode closes: the deadline stays.
			step{at: 9, in: "b1=A/Up,Up", want: "@orders=held(A/B,18) orders=held(a1,18,dr-conflict)",
				logs: []string{"ERROR " + MsgConflictReturn + "|vpn=orders"}},
			step{at: 18, want: "orders=refuse(dr-conflict)"},
		)
	})
}

func TestSC65ProxyStartDuringConflict(t *testing.T) {
	t.Run("ha", func(t *testing.T) {
		// Replica Y restarts at 0 while both nodes read Local Active.
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=A", want: "main=refuse(starting)"},
			// Both confirmed: conflict, nothing to hold; warm-up is over.
			step{at: 3, want: "A=Unresolved(ha-conflict) A.ep=3-18:- main=refuse(ha-conflict) warm=false"},
			step{at: 6, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 9, want: "main=refuse(ha-conflict)"},
		)
	})
	t.Run("dr", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Up,Standby b1=A/Up,Up", want: "orders=refuse(starting)"},
			step{at: 3, want: "orders=refuse(dr-conflict)"}, step{at: 6, want: "orders=refuse(dr-conflict)"},
		)
	})
	// The variant "nodes confirmed one round apart" of SC65 (scenarios.md
	// 4.8), tables (A) to (C) and the `dr` table. The node confirmed first
	// is resolved for one round (R13 rule 2), but the pair was never seen as
	// active and standby, so the conflict declared in the next round has no
	// held target and is refused at once (R30 point 2, H41, E64).
	for _, first := range []string{"pending", "connect"} {
		t.Run("ha, nodes confirmed one round apart, A: a2 reads "+first+" at 0", func(t *testing.T) {
			f := ha(t)
			f.run(
				step{at: 0, in: "a1=A a2=" + first, want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(starting) warm=true"},
				// a1 is the one node confirmed: served, and warm-up is over.
				step{at: 3, in: "a2=A", want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.ep=- A.seen=false main=dial(a1) warm=false",
					nologs: []string{"ERROR"}},
				// a2 is confirmed too, on fresh answers. a1 was served last, but
				// no round saw a2 answer N beside it: nothing is held, and the
				// ERROR says why.
				step{at: 6, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=6-21:- A.prev=- main=refuse(ha-conflict) mgmt=refuse(ha-conflict)",
					decide: "main=refuse(ha-conflict)",
					logs:   []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=\"" + HeldNotSettled + "\"|deadline=" + f.logTime(21)}},
				step{at: 18, want: "main=refuse(ha-conflict)", decide: "main=refuse(ha-conflict)"},
				step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict) mgmt=refuse(ha-conflict)", nologs: []string{"WARN", "ERROR"}},
			)
			if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
				t.Errorf("WARN logged %d times with nothing held", n)
			}
		})
	}
	t.Run("ha, nodes confirmed one round apart, B: a1 is pending at 3", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=A", want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(starting) warm=true"},
			// a1's rise count is kept through its pending round (R10), but it
			// is not ACTIVE yet: a2 is the one node confirmed.
			step{at: 3, in: "a1=pending", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.ep=- A.seen=false main=dial(a2) warm=false",
				nologs: []string{"ERROR"}},
		)
		// Rule 2, not an inconclusive round of rule 1.
		if s, _ := f.store.Snapshot().Site("a"); s.Inconclusive {
			t.Errorf("the round at 3 is marked inconclusive")
		}
		f.run(
			// a1's second A confirms it, on fresh answers. a2 was served last,
			// but the pair was not seen settled: nothing is held.
			step{at: 6, in: "a1=A", want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=6-21:- A.prev=- main=refuse(ha-conflict) mgmt=refuse(ha-conflict)",
				decide: "main=refuse(ha-conflict)",
				logs:   []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=\"" + HeldNotSettled + "\"|deadline=" + f.logTime(21)}},
			step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict) mgmt=refuse(ha-conflict)", nologs: []string{"WARN", "ERROR"}},
		)
	})
	t.Run("ha, C: a2 is unreachable at 0 and 3, then answers A", func(t *testing.T) {
		// a2 gave no answer in the run of dial results that began at 3, so
		// no round saw it answer N beside the dial of a1.
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=connect", want: "main=refuse(starting) warm=true"},
			step{at: 3, want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.seen=false main=dial(a1) warm=false"},
			step{at: 6, in: "a2=A", want: "a2=UNKNOWN A=Resolved(a1) A.seen=false main=dial(a1)", nologs: []string{"ERROR"}},
			step{at: 9, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=9-24:- main=refuse(ha-conflict) mgmt=refuse(ha-conflict)",
				decide: "main=refuse(ha-conflict)",
				logs:   []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=\"" + HeldNotSettled + "\"|deadline=" + f.logTime(24)}},
			step{at: 24, want: "main=refuse(ha-conflict)", nologs: []string{"WARN"}},
		)
	})
	t.Run("ha, C, the counter-case: a2 answers N once first", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=connect", want: "main=refuse(starting) warm=true"},
			// One N from a2 beside the dial of a1: the pair is seen settled.
			step{at: 3, in: "a2=N", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) A.seen=true main=dial(a1) mgmt=dial(a2)"},
			step{at: 6, in: "a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1) A.seen=true"},
			// The conflict has a held target, as in SC12.
			step{at: 9, want: "a1=ACTIVE a2=ACTIVE A=Held(a1,24,ha-conflict) A.ep=9-24:a1 main=held(a1,24,ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=a1|deadline=" + f.logTime(24)}},
			step{at: 24, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", logs: []string{"WARN " + MsgConflictRefuse + "|held=a1"}},
		)
	})
	t.Run("dr, sites confirmed one round apart", func(t *testing.T) {
		// The same for a VPN: site A is confirmed and served a round before
		// site B, whose first reading of the VPN is Up.
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Up,Standby b1=pending", want: "orders=refuse(starting) warm=true"},
			step{at: 3, in: "b1=A/Up,Up", want: "a1=ACTIVE b1=UNKNOWN @orders.val=Up/none @orders=A/- @orders.seen=false orders=dial(a1) warm=false",
				nologs: []string{"ERROR " + MsgConflict}},
			// No round read site B as other than Up beside the dial of A:
			// nothing is held.
			step{at: 6, want: "b1=ACTIVE @orders.val=Up/Up @orders=refuse(dr-conflict) @orders.ep=6-21:- orders=refuse(dr-conflict)",
				decide: "orders=refuse(dr-conflict)",
				logs:   []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=\"" + HeldNotSettled + "\"|deadline=" + f.logTime(21)}},
			step{at: 21, want: "orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
		)
	})
	t.Run("dr, the counter-case: site B reads Standby for one round first", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Up,Standby b1=pending", want: "orders=refuse(starting) warm=true"},
			step{at: 3, in: "b1=A/Standby,Up", want: "b1=UNKNOWN @orders=A/- @orders.seen=false orders=dial(a1)"},
			// One current reading other than Up at B beside the dial of A:
			// the VPN is seen settled.
			step{at: 6, want: "b1=ACTIVE @orders.val=Up/Standby @orders=A/B @orders.seen=true orders=dial(a1)"},
			step{at: 9, in: "b1=A/Up,Up", want: "@orders=held(A/B,24) @orders.ep=9-24:A/B orders=held(a1,24,dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=a|deadline=" + f.logTime(24)}},
			step{at: 24, want: "orders=refuse(dr-conflict)", logs: []string{"WARN " + MsgConflictRefuse + "|vpn=orders"}},
		)
	})
}

func TestSC66BothNodesOfConflictGoUnread(t *testing.T) {
	// SEMP is lost on both nodes after their last A at 12.
	unread := func(t *testing.T) *fixture {
		f := conflictSC12(t)
		f.run(
			step{at: 9}, step{at: 12, want: "A=Held(a1,21,ha-conflict)"},
			step{at: 15, in: "a1=pending a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			// Both keep a latest A through the pending round and claim until
			// 33, also once they are UNKNOWN.
			step{at: 18, in: "a1=timeout a2=timeout", want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21,ha-conflict)"},
			step{at: 21, clock: true, decide: "main=refuse(ha-conflict)"},
			// Both still claim; the previous target is cleared.
			step{at: 21, want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(ha-conflict) A.prev=- main=refuse(ha-conflict)"},
			step{at: 24, want: "A=Unresolved(ha-conflict)"},
			step{at: 27, want: "A=Unresolved(ha-conflict)"},
		)
		return f
	}
	t.Run("signal-lost from the last A + 21 s", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 30, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			// No claim left and no previous target.
			step{at: 33, want: "A=Unresolved(signal-lost) main=refuse(signal-lost) A.open=true"},
			step{at: 36}, step{at: 39}, step{at: 42, want: "A.open=true"},
			// No round has seen the conflict after 30.
			step{at: 45, in: "a1=A", want: "A.open=false a1=UNKNOWN"},
			step{at: 48, want: "A=Resolved(a1) main=dial(a1)"},
			step{at: 51, in: "a2=A", want: "A=Resolved(a1) A.seen=false"},
			// A new episode. a1 was confirmed and served first, but a2 gave
			// no N in that run of dial results: nothing is held (R30 point
			// 2, H41).
			step{at: 54, want: "A=Unresolved(ha-conflict) A.ep=54-69:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=\"" + HeldNotSettled + "\""}, nologs: []string{"WARN"}},
		)
	})
	t.Run("SEMP back before 33: the run goes on", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 30, in: "a1=A a2=A", want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(ha-conflict)"},
			step{at: 33, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
	t.Run("back later, both confirmed in one round", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 30}, step{at: 33, want: "A=Unresolved(signal-lost)"},
			step{at: 36, in: "a1=A a2=A", want: "main=refuse(signal-lost)"},
			// Within the episode past its deadline: refused at once.
			step{at: 39, want: "A=Unresolved(ha-conflict) A.ep=6-21:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflictReturn}},
		)
	})
	t.Run("back after the episode closed, both confirmed in one round", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 30}, step{at: 33}, step{at: 36}, step{at: 39}, step{at: 42, want: "A.open=true"},
			// No round has seen the conflict after 30: the episode closes.
			step{at: 45, in: "a1=A a2=A", want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost) A.open=false main=refuse(signal-lost)"},
			// A new episode with nothing held, since the result before it was
			// a refusal (R30 point 2): ha-conflict at once, and no WARN.
			step{at: 48, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=48-63:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=\"" + HeldNone + "\""}, nologs: []string{"WARN"}},
		)
	})
	t.Run("back later, one confirmed first", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 30}, step{at: 33},
			step{at: 36, in: "a1=A"},
			step{at: 39, in: "a2=A", want: "A=Resolved(a1) main=dial(a1)"},
			// The other's confirmation brings the conflict back, refused
			// at once while the episode is open.
			step{at: 42, want: "A=Unresolved(ha-conflict) A.open=true main=refuse(ha-conflict)"},
		)
	})
}

func TestSC67ClaimerGoesUnread(t *testing.T) {
	// a2's SEMP fails after its last A at 9.
	unread := func(t *testing.T) *fixture {
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			step{at: 12, in: "a2=pending", want: "a2=ACTIVE A=Held(a1,21,ha-conflict)"},
			step{at: 15, in: "a2=timeout", want: "a2=UNKNOWN A=Held(a1,21,ha-conflict)"},
			step{at: 18, want: "a2=UNKNOWN A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 24}, step{at: 27, want: "A=Unresolved(ha-conflict)"},
			// The claim ended at a2's last A + 21 s.
			step{at: 30, want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) A.open=true main=dial(a1)"},
		)
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a2"})
		if !n.ClaimEnd.Equal(f.at(30)) {
			t.Errorf("a2's claim end = %s, want 30", f.secs(n.ClaimEnd))
		}
		return f
	}
	t.Run("the episode closes at 42", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 33}, step{at: 36}, step{at: 39, want: "A.open=true"},
			// No conflict round after 27.
			step{at: 42, in: "a2=A", want: "A.open=false A.seen=false"},
			// Confirmed after 42: a new conflict. a2 gave no N since a1 was
			// resolved again at 30, so nothing is held (R30 point 2, H41).
			step{at: 45, want: "A=Unresolved(ha-conflict) A.ep=45-60:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=\"" + HeldNotSettled + "\""}},
		)
	})
	t.Run("a2 reads N once after 30, then A: a1 is held again", func(t *testing.T) {
		f := unread(t)
		f.run(
			// One N from a2 beside the dial of a1: seen settled again.
			step{at: 33, in: "a2=N", want: "a2=NOT_ACTIVE A=Resolved(a1) A.seen=true"},
			step{at: 36, in: "a2=timeout"}, step{at: 39}, step{at: 42, in: "a2=A", want: "A.open=false A.seen=true"},
			// Confirmed after 42: a new conflict, a1 held again.
			step{at: 45, want: "A=Held(a1,60,ha-conflict) A.ep=45-60:a1", logs: []string{"ERROR " + MsgConflict + "|held=a1"}},
		)
	})
	t.Run("a2 confirmed again by 42", func(t *testing.T) {
		f := unread(t)
		f.run(
			step{at: 33, in: "a2=A", want: "A=Resolved(a1)"},
			// Back in the same episode by the standard test: refused at
			// once, a failing SEMP renews no hold.
			step{at: 36, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
}

func TestSC68HeldNodeGoesUnread(t *testing.T) {
	t.Run("a1 unread after its last A at 9", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			step{at: 12, in: "a1=pending", want: "a1=ACTIVE A=Held(a1,21,ha-conflict)"},
			// a1's own hold of R14 runs from 15 to 30 but bounds nothing.
			step{at: 15, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21,ha-conflict)"},
			step{at: 18, want: "a1=UNKNOWN A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 24}, step{at: 27, want: "A=Unresolved(ha-conflict)"},
			// The claim ended at a1's last A + 21 s.
			step{at: 30, want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("the cut one round earlier", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"},
			// a1's request is still running in the round that confirms a2:
			// a2 is resolved on its fresh A (H40).
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// No hold: a1 is not the target when it leaves ACTIVE.
			step{at: 9, in: "a1=timeout", want: "a1=UNKNOWN A=Resolved(a2) main=dial(a2)"},
			step{at: 12, want: "a1=UNKNOWN A=Resolved(a2) A.open=false main=dial(a2)"},
		)
		if n := f.countLogs("ERROR") + f.countLogs("INFO "+MsgHoldStart); n != 0 {
			t.Errorf("%d ERROR and hold lines, want none", n)
		}
	})
	t.Run("a1's SEMP back in time for the round at 9", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "A=Resolved(a2)"},
			// Fresh answers from both: the held target is the node served
			// last.
			step{at: 9, in: "a1=A", want: "a1=ACTIVE A=Held(a2,24,ha-conflict) main=held(a2,24,ha-conflict)"},
			step{at: 24, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
	t.Run("a1's SEMP back at 12", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending"},
			step{at: 9, in: "a1=timeout", want: "A=Resolved(a2)"},
			// a1 is UNKNOWN and needs two A: declared at 15.
			step{at: 12, in: "a1=A", want: "a1=UNKNOWN A=Resolved(a2) main=dial(a2)"},
			step{at: 15, want: "a1=ACTIVE A=Held(a2,30,ha-conflict) main=held(a2,30,ha-conflict)"},
			step{at: 30, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
}

func TestSC69HAConflictAndDRConflictAtOnce(t *testing.T) {
	both := func(t *testing.T) *fixture {
		f := dr21(t)
		f.run(
			step{at: 3, in: "a2=A/Up,Standby"},
			// The standby-site slots rest on the hold of the active site too.
			step{at: 6, want: "A=Held(a1,21,ha-conflict) @orders=A/B orders=held(a1,21,ha-conflict) orders.sa=held(b1,21,ha-conflict)"},
			step{at: 9},
			// The route's deadline is the earlier of the two holds.
			step{at: 12, in: "b1=A/Up,Up", want: "A=Held(a1,21,ha-conflict) @orders.val=Up/Up @orders=held(A/B,27) " +
				"orders=held(a1,21,ha-conflict) orders.sa=held(b1,27,dr-conflict) orders.as=refuse(standby-unavailable)"},
		)
		return f
	}
	t.Run("both last", func(t *testing.T) {
		f := both(t)
		f.run(
			step{at: 18, want: "orders=held(a1,21,ha-conflict)"},
			step{at: 21, clock: true, decide: "orders=refuse(ha-conflict)"},
			// a1 and a2 read Up, so A counts Up and the DR conflict stays.
			step{at: 21, want: "A=Unresolved(ha-conflict) @orders=held(A/B,27) orders=refuse(ha-conflict) " +
				"orders.as=refuse(ha-conflict) orders.sa=held(b1,27,dr-conflict)"},
			step{at: 24, want: "orders=refuse(ha-conflict)"},
			step{at: 27, want: "A=Unresolved(ha-conflict) @orders=refuse(dr-conflict) orders=refuse(dr-conflict) " +
				"orders.as=refuse(dr-conflict) orders.sa=refuse(dr-conflict)"},
		)
	})
	t.Run("each ends on its own answer", func(t *testing.T) {
		f := both(t)
		f.run(
			// A node of A that reads N ends the HA conflict.
			step{at: 15, in: "a2=N/Down,Down", want: "A=Resolved(a1) @orders=held(A/B,27) orders=held(a1,27,dr-conflict)"},
			// A site that stops reading Up ends the DR conflict.
			step{at: 18, in: "b1=A/Standby,Up", want: "@orders=A/B orders=dial(a1)"},
		)
	})
	t.Run("a kept reading of the held site does not bound the standby-site slots", func(t *testing.T) {
		// a1's VPN list fails from 3 on, so its Up is kept until 21; a2 reads
		// Up, so A still counts Up after that end (R30 point 9).
		f := dr21(t)
		f.run(
			step{at: 3, in: "a1=A/timeout a2=A/Up,Standby"},
			step{at: 6, want: "A=Held(a1,21,ha-conflict)"},
			step{at: 9},
			step{at: 12, in: "b1=A/Up,Up", want: "@orders.val=Up~21/Up @orders=held(A/B,27) " +
				"orders=held(a1,21,ha-conflict) orders.sa=held(b1,27,dr-conflict)"},
			step{at: 21, clock: true, decide: "orders=refuse(ha-conflict) orders.sa=held(b1,27,dr-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) orders.sa=held(b1,27,dr-conflict)"},
		)
	})
	t.Run("the HA conflict alone bounds the standby-site slots", func(t *testing.T) {
		// Without the promotion at B the VPN result is not held: from 21 site
		// A is Unresolved(ha-conflict), its value is none and every slot of
		// orders resets with ha-conflict (R21 rule 3). So standby/active
		// rests on A's hold as the default slot does (R24).
		f := dr21(t)
		f.run(
			step{at: 3, in: "a2=A/Up,Standby"},
			step{at: 6, want: "A=Held(a1,21,ha-conflict) @orders=A/B orders=held(a1,21,ha-conflict) orders.sa=held(b1,21,ha-conflict)"},
			step{at: 18, want: "orders=held(a1,21,ha-conflict) orders.sa=held(b1,21,ha-conflict)"},
			step{at: 21, clock: true, decide: "orders=refuse(ha-conflict) orders.sa=refuse(ha-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) @orders.val=none/Standby @orders=refuse(ha-conflict) " +
				"orders=refuse(ha-conflict) orders.sa=refuse(ha-conflict)"},
		)
	})
}

func TestSC70ReloadDuringConflict(t *testing.T) {
	hold := func(d int) func(*Settings) {
		return func(s *Settings) { s.Resolution.Hold = time.Duration(d) * sec }
	}
	t.Run("hold 15s to 10s at 10", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			step{at: 10, reload: hold(10), want: "A=Held(a1,16,ha-conflict) main=held(a1,16,ha-conflict)"},
			step{at: 12, want: "A=Held(a1,16,ha-conflict)"}, step{at: 15, want: "A=Held(a1,16,ha-conflict)"},
			step{at: 16, clock: true, decide: "main=refuse(ha-conflict)"},
			step{at: 18, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
	t.Run("hold 15s to 5s at 13", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9}, step{at: 12},
			// The deadline 11 has passed: not a kept Held(a1, until 11).
			step{at: 13, reload: hold(5), want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", nologs: []string{"WARN"}},
			// The WARN comes with the round at 15.
			step{at: 15, want: "A=Unresolved(ha-conflict)", logs: []string{"WARN " + MsgConflictRefuse + "|held=a1"}},
		)
	})
	t.Run("hold 15s to 60s at 10", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			// Never lengthened.
			step{at: 10, reload: hold(60), want: "A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			step{at: 18, want: "A=Held(a1,21,ha-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict)"},
		)
	})
	t.Run("hold 15s to 60s at 25", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9}, step{at: 21, want: "A=Unresolved(ha-conflict)"}, step{at: 24},
			// The deadline has passed and stays passed.
			step{at: 25, reload: hold(60), want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 27, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
	t.Run("a change that touches no node and no pin", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			// The site keeps the result of the round at 9: no cut, no flap.
			step{at: 10, reload: func(s *Settings) {
				s.Listeners = append(s.Listeners, route("extra", "", "active", model.SelectorActive))
			}, want: "A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict) extra=held(a1,21,ha-conflict)",
				nologs: []string{"INFO " + MsgSiteResult, "INFO " + MsgHoldStart, "INFO " + MsgHoldEnd, "INFO " + MsgRouteTarget + "|listener=main"}},
			step{at: 18, want: "main=held(a1,21,ha-conflict)"},
			step{at: 21, want: "main=refuse(ha-conflict)"},
		)
	})
	t.Run("during SC67: hold to 60s at 10, then to 30s at 20", func(t *testing.T) {
		f := conflictSC12(t)
		claimEnd := func() string {
			n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a2"})
			return f.secs(n.ClaimEnd)
		}
		f.run(step{at: 9}, step{at: 10, reload: hold(60), want: "A=Held(a1,21,ha-conflict)"})
		if got := claimEnd(); got != "30" {
			t.Errorf("a2's claim end after the first reload = %s, want 30", got)
		}
		f.run(
			step{at: 12, in: "a2=pending"}, step{at: 15, in: "a2=timeout"},
			step{at: 18, want: "A=Held(a1,21,ha-conflict)"},
			step{at: 20, reload: hold(30), want: "A=Held(a1,21,ha-conflict)"},
		)
		if got := claimEnd(); got != "30" {
			t.Errorf("a2's claim end after the second reload = %s, want 30", got)
		}
		f.run(
			step{at: 21, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 24}, step{at: 27, want: "A=Unresolved(ha-conflict)"},
			step{at: 30, want: "A=Resolved(a1) main=dial(a1)"},
		)
	})
	t.Run("during SC34 with P = 10: hold to 60s at 15", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			step{at: 6, in: "a1=timeout", want: "A=Held(a1,21)"}, step{at: 9},
			step{at: 12, in: "b1=A/Up,Up", want: "@orders=held(A/B,27) orders=held(a1,21)"},
			// a1's reading end stays 21 and the deadline 27; the hold of
			// R14 becomes 6 + 60, but the route's deadline is the earliest.
			step{at: 15, reload: hold(60), want: "A=Held(a1,66) @orders.val=Up~21/Up @orders=held(A/B,27) orders=held(a1,21)"},
			step{at: 15, want: "A=Held(a1,66) @orders=held(A/B,27) orders=held(a1,21)"},
			step{at: 18, want: "orders=held(a1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost)"},
			step{at: 21, want: "A=Held(a1,66) @orders.val=none/Up @orders=B/- orders=dial(b1)"},
		)
	})
	t.Run("a1's host changed at 10", func(t *testing.T) {
		for answer, want := range map[string]string{
			// a1's first answer A keeps it refused, N gives Resolved(a2).
			"a1=A": "A=Unresolved(ha-conflict) main=refuse(ha-conflict)",
			"a1=N": "A=Resolved(a2) main=dial(a2)",
		} {
			f := conflictSC12(t)
			f.run(
				step{at: 9},
				// a1 is no longer the held target and keeps its claim:
				// ha-conflict at the commit, not signal-lost.
				step{at: 10, reload: func(s *Settings) { s.Nodes[0].Host = "other.example" },
					want: "a1=UNKNOWN A=Unresolved(ha-conflict) A.ep=6-21:- main=refuse(ha-conflict)"},
				step{at: 12, in: answer, want: want},
			)
		}
	})
	t.Run("a2's probe host changed at 10", func(t *testing.T) {
		for answer, want := range map[string]string{
			"a2=A": "A=Unresolved(ha-conflict) main=refuse(ha-conflict)",
			"a2=N": "A=Resolved(a1) main=dial(a1)",
		} {
			f := conflictSC12(t)
			f.run(
				step{at: 9},
				// Both nodes still claim; the episode keeps no held target.
				step{at: 10, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "probe.example" },
					want: "a2=UNKNOWN A=Unresolved(ha-conflict) A.ep=6-21:- main=refuse(ha-conflict)"},
				step{at: 12, in: answer, want: want},
			)
		}
	})
	t.Run("a DR conflict: the probe host of b2 changed at 10", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3}, step{at: 6, in: "b1=A/Up,Up", want: "@orders=held(A/B,21) orders=held(a1,21,dr-conflict)"}, step{at: 9},
			// Site B is computed again and stays Resolved(b1); the VPN rests
			// on a1 and b1, not on b2: the hold is not cut.
			step{at: 10, reload: func(s *Settings) { s.Nodes[3].ProbeHost = "probe.example" },
				want: "b2=UNKNOWN B=Resolved(b1) @orders=held(A/B,21) @orders.ep=6-21:A/B orders=held(a1,21,dr-conflict)"},
			step{at: 18, want: "orders=held(a1,21,dr-conflict)"},
			step{at: 21, want: "orders=refuse(dr-conflict)"},
		)
	})
	t.Run("pinned_site of the VPN removed at 10", func(t *testing.T) {
		set := dr11Settings()
		set.VPNs[0].PinnedSite = "a"
		f := newFixture(t, set)
		f.steady("a1=A/Up,Standby b1=A/Up,Up")
		f.run(
			step{at: 9, want: "@orders=A/- @orders.open=false orders=dial(a1)"},
			// No episode was open: dr-conflict at once.
			step{at: 10, reload: func(s *Settings) { s.VPNs[0].PinnedSite = "" },
				want: "@orders=refuse(dr-conflict) @orders.open=false orders=refuse(dr-conflict)"},
			// The next round opens the episode with nothing held.
			step{at: 12, want: "@orders=refuse(dr-conflict) @orders.ep=12-27:- orders=refuse(dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=\"" + HeldNone + "\""}},
			step{at: 27, want: "orders=refuse(dr-conflict)", nologs: []string{"WARN"}},
		)
	})
	t.Run("a DR conflict: pinned_site set at 10, then removed at 13", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3}, step{at: 6, in: "b1=A/Up,Up", want: "@orders=held(A/B,21)"}, step{at: 9},
			// The VPN no longer conflicts: b1, pinned.
			step{at: 10, reload: func(s *Settings) { s.VPNs[0].PinnedSite = "b" }, want: "@orders=B/- orders=dial(b1)"},
			step{at: 12, want: "@orders=B/- orders=dial(b1) @orders.open=true"},
			// The re-evaluation meets the conflict: refused at once, and
			// the open episode keeps no held target.
			step{at: 13, reload: func(s *Settings) { s.VPNs[0].PinnedSite = "" },
				want: "@orders=refuse(dr-conflict) @orders.ep=6-21:- orders=refuse(dr-conflict)"},
			// The round at 15 brings the conflict back with nothing held.
			step{at: 15, want: "@orders=refuse(dr-conflict) @orders.ep=6-21:- orders=refuse(dr-conflict)"},
			step{at: 18, want: "orders=refuse(dr-conflict)"},
		)
	})
}

// TestSC71TargetSilentWhileOtherConfirmed is the case of H40 (E62): a2 is
// confirmed on a fresh A while the answer of the target a1 is running.
func TestSC71TargetSilentWhileOtherConfirmed(t *testing.T) {
	// a2 reads A from 3. The round at 6 confirms it while a1's answer is
	// still running: the brokers elect one active node between them, so the
	// A is positive confirmation and a2 is dialled at once (R13 rule 1).
	confirmed := func(t *testing.T) *fixture {
		t.Helper()
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=A", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) A.sb=a2 main=dial(a1) mgmt=dial(a2)"},
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=- A.prev=a2 A.ep=- main=dial(a2) mgmt=refuse(standby-unavailable)",
				decide: "main=dial(a2) mgmt=refuse(standby-unavailable)",
				logs:   []string{"INFO " + MsgSiteResult + "|site=a|result=Resolved|node=a2|state=resolved", "INFO " + MsgRouteTarget + "|listener=main|route=r|from=a/a1|to=a/a2|state=dial"},
				nologs: []string{"ERROR", "WARN", "INFO " + MsgHoldStart}},
			// A connection between the rounds is dialled to a2.
			step{at: 7.5, clock: true, decide: "main=dial(a2)"},
		)
		// Not a conflict round: it is marked inconclusive, with a1 running.
		s, _ := f.store.Snapshot().Site("a")
		if !s.Inconclusive || len(s.InconclusiveNodes) != 1 || s.InconclusiveNodes[0] != "a1" {
			t.Fatalf("mark %v %v, want inconclusive with a1 running", s.Inconclusive, s.InconclusiveNodes)
		}
		return f
	}
	t.Run("a1 goes silent and a2 reads N: refused from 12", func(t *testing.T) {
		f := confirmed(t)
		f.run(
			// a1 leaves ACTIVE unread. It is not the target, so no hold starts
			// (R14, E62). a2 answers N once: a suspect that is the previous
			// target, still dialled (R13 rule 3).
			step{at: 9, in: "a1=timeout a2=N", want: "a1=UNKNOWN a2=ACTIVE* A=Resolved(a2) A.sb=- A.prev=a2 main=dial(a2) mgmt=refuse(standby-unavailable)",
				decide: "main=dial(a2)",
				logs:   []string{"INFO " + MsgVerdict + "|site=a|node=a1|from=ACTIVE|to=UNKNOWN"},
				nologs: []string{"ERROR", "WARN", "INFO " + MsgHoldStart, "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget, "INFO " + MsgVerdict + "|node=a2"}},
			step{at: 10.5, clock: true, decide: "main=dial(a2)"},
		)
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s, want none: a1 is not the target", got)
		}
		f.run(
			// a2 leaves ACTIVE on its second N. No node is ACTIVE and a1 is
			// unread: refused, with nothing to hold (R13 rule 5).
			step{at: 12, want: "a1=UNKNOWN a2=NOT_ACTIVE A=Unresolved(signal-lost) A.sb=- A.prev=a2 main=refuse(signal-lost) mgmt=refuse(signal-lost)",
				decide: "main=refuse(signal-lost)",
				logs:   []string{"INFO " + MsgVerdict + "|site=a|node=a2|from=ACTIVE|to=NOT_ACTIVE", "INFO " + MsgSiteResult + "|site=a|state=signal-lost", "INFO " + MsgRouteTarget + "|listener=main|route=r|from=a/a2|state=signal-lost"},
				nologs: []string{"ERROR", "WARN", "INFO " + MsgHoldStart, "INFO " + MsgVerdict + "|node=a1"}},
			step{at: 13.5, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 15, want: "a1=UNKNOWN a2=NOT_ACTIVE A=Unresolved(signal-lost) main=refuse(signal-lost) mgmt=refuse(signal-lost)",
				nologs: []string{"INFO " + MsgSiteResult, "INFO " + MsgRouteTarget}},
			step{at: 18, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)", decide: "main=refuse(signal-lost)"},
		)
		// The first dial, a1 to a2 at 6, and a2 to no node at 12.
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 3 {
			t.Errorf("route_target_changes_total = %v, want 3", got)
		}
		if n := f.countLogs("INFO "+MsgHoldStart) + f.countLogs("ERROR") + f.countLogs("WARN"); n != 0 {
			t.Errorf("%d hold, ERROR and WARN lines, want none", n)
		}
	})
	t.Run("a1 goes silent and a2 keeps answering A: the takeover stands", func(t *testing.T) {
		f := confirmed(t)
		f.run(
			// a2 is the one node confirmed (R13 rule 2): nothing changes for
			// a connection, and nothing is held for a1.
			step{at: 9, in: "a1=timeout", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.sb=- main=dial(a2) mgmt=refuse(standby-unavailable)",
				decide: "main=dial(a2)",
				nologs: []string{"ERROR", "WARN", "INFO " + MsgHoldStart, "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget}},
			// a1 answers N: it is the standby node.
			step{at: 12, in: "a1=N", want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2) mgmt=dial(a1)"},
		)
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 2 {
			t.Errorf("route_target_changes_total = %v, want 2", got)
		}
	})
	t.Run("a1 answers A after all: the conflict holds a2", func(t *testing.T) {
		f := confirmed(t)
		f.run(
			// Fresh answers from both: a conflict. The held target is the
			// node of the result published last before it, a2 (R30 point 2).
			step{at: 9, in: "a1=A", want: "a1=ACTIVE a2=ACTIVE A=Held(a2,24,ha-conflict) A.ep=9-24:a2 main=held(a2,24,ha-conflict)",
				decide: "main=held(a2,24,ha-conflict)",
				logs:   []string{"ERROR " + MsgConflict + "|site=a|held=a2|deadline=" + f.logTime(24)},
				nologs: []string{"INFO " + MsgRouteTarget + "|listener=main"}},
			step{at: 24, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", decide: "main=refuse(ha-conflict)"},
		)
	})
	t.Run("both nodes read A from the start: refused at once", func(t *testing.T) {
		// SC65: nothing was dialled before, so nothing is held.
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=A", want: "main=refuse(starting) warm=true"},
			step{at: 3, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=3-18:- A.prev=- main=refuse(ha-conflict) mgmt=refuse(ha-conflict) warm=false",
				logs: []string{"ERROR " + MsgConflict + "|site=a|held=\"" + HeldNone + "\""}},
			step{at: 6, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", decide: "main=refuse(ha-conflict)"},
		)
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 0 {
			t.Errorf("route_target_changes_total = %v, want 0: no node was dialled", got)
		}
	})
}
