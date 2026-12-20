package state

import (
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The scenarios of docs/plan/scenarios.md 4.1 (HA only), each replayed at
// the times its table gives. SC25 and SC26 are removed stubs and have no
// test.

func ha(t *testing.T) *fixture {
	t.Helper()
	return newFixture(t, haSettings())
}

// haSteady is a1 HA-active and a2 standby, confirmed, with warm-up over.
func haSteady(t *testing.T) *fixture {
	t.Helper()
	f := ha(t)
	f.steady("a1=A a2=N")
	return f
}

const steadyHA = "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) A.sb=a2 main=dial(a1) mgmt=dial(a2) warm=false"

func TestSC1SteadyState(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, want: steadyHA},
		step{at: 6, want: steadyHA, decide: "main=dial(a1)"},
	)
}

func TestSC2ProxyStart(t *testing.T) {
	t.Run("no memory", func(t *testing.T) {
		f := ha(t)
		f.run(
			// Before round 0 closes: the initial snapshot.
			step{at: -1, clock: true, want: "main=refuse(starting) warm=true", decide: "main=refuse(starting)"},
			step{at: 0, in: "a1=A a2=N", want: "a1=UNKNOWN a2=NOT_ACTIVE main=refuse(starting) warm=true"},
			step{at: 3, lag: 2, want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1) warm=true"},
			step{at: 6, lag: 2, want: "main=dial(a1) warm=false"},
		)
	})
	t.Run("active node dead at start", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=pending a2=N", want: "main=refuse(starting)"},
			step{at: 3, in: "a1=timeout", want: "main=refuse(starting)"},
			// Nothing to hold: signal-lost after warm-up.
			step{at: 6, in: "a1=pending", want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost) warm=false"},
			step{at: 9, in: "a1=timeout", want: "main=refuse(signal-lost)"},
		)
	})
	t.Run("SEMP failing at start", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=connect a2=connect", want: "main=refuse(starting)"},
			step{at: 3},
			step{at: 6, want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			// SEMP answers: then TM1.
			step{at: 9, in: "a1=A a2=N", want: "a1=UNKNOWN main=refuse(signal-lost)"},
			step{at: 12, want: "a1=ACTIVE main=dial(a1)"},
		)
	})
}

func TestSC3ConfigReload(t *testing.T) {
	t.Run("nothing about a node", func(t *testing.T) {
		f := haSteady(t)
		before := f.store.Snapshot().Round()
		f.run(step{at: 1, reload: func(s *Settings) {
			s.Listeners = append(s.Listeners, route("extra", "", "active", model.SelectorActive))
		}, want: steadyHA + " extra=dial(a1)"})
		if got := f.store.Snapshot().Round(); got != before {
			t.Errorf("the re-evaluation changed the round record: %+v, want %+v", got, before)
		}
	})
	t.Run("the target's host", func(t *testing.T) {
		for name, change := range map[string]func(*model.NodeSpec){
			"host":       func(n *model.NodeSpec) { n.Host = "other.example" },
			"probe host": func(n *model.NodeSpec) { n.ProbeHost = "probe.example" },
			"scheme":     func(n *model.NodeSpec) { n.SempScheme = model.SchemeHTTP },
			"port":       func(n *model.NodeSpec) { n.SempPort = 8080 },
		} {
			t.Run(name, func(t *testing.T) {
				f := haSteady(t)
				f.run(
					// signal-lost at once, never held.
					step{at: 1, reload: func(s *Settings) { change(&s.Nodes[0]) },
						want:   "a1=UNKNOWN A=Unresolved(signal-lost) A.prev=- main=refuse(signal-lost) warm=false",
						nologs: []string{"INFO " + MsgHoldStart}},
					// Dialled again 3 to 6 s later (TM1).
					step{at: 3, want: "a1=UNKNOWN main=refuse(signal-lost)"},
					step{at: 6, want: "a1=ACTIVE main=dial(a1)"},
				)
			})
		}
	})
	t.Run("hold", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6},
			step{at: 9, want: "A=Held(a1,24) main=held(a1,24)"},
			// A running hold of R14 ends at start + the new value.
			step{at: 10, reload: func(s *Settings) { s.Resolution.Hold = 30 * sec }, want: "A=Held(a1,39) main=held(a1,39)"},
			step{at: 12, want: "A=Held(a1,39)"},
			step{at: 13, reload: func(s *Settings) { s.Resolution.Hold = 4 * sec },
				want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			// A hold that has ended is not revived by a longer hold.
			step{at: 14, reload: func(s *Settings) { s.Resolution.Hold = 60 * sec }, want: "A=Unresolved(signal-lost)"},
			step{at: 15, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
		)
	})
	t.Run("a VPN added", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady("a1=A/Up,Standby b1=A/Standby,Up")
		add := func(s *Settings) {
			s.VPNs = append(s.VPNs, model.VPNSpec{Name: "billing"})
			s.Listeners = append(s.Listeners, route("billing", "billing", "active", model.SelectorActive))
		}
		f.run(
			// Value none; its routes reset with starting until the first
			// round after the reload has been published.
			step{at: 1, reload: add, want: "@billing.val=none/none billing=refuse(starting) orders=dial(a1) warm=false"},
			step{at: 3, in: "a1=A/Up,Standby,Up b1=A/Standby,Up,Standby", want: "@billing=A/B billing=dial(a1)"},
		)
		g := newFixture(t, dr11Settings())
		g.steady("a1=A/Up,Standby b1=A/Standby,Up")
		g.run(
			step{at: 1, reload: add, want: "billing=refuse(starting)"},
			// signal-lost if it still has no reading.
			step{at: 3, in: "a1=A/timeout b1=A/timeout", want: "@billing=refuse(signal-lost) billing=refuse(signal-lost)"},
		)
	})
	t.Run("a route added over an existing VPN", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady("a1=A/Up,Standby b1=A/Standby,Up")
		f.run(step{at: 1, reload: func(s *Settings) {
			s.Listeners = append(s.Listeners, route("orders2", "orders", "active", model.SelectorActive))
		}, want: "orders2=dial(a1) warm=false"})
	})
	t.Run("warm-up is not re-entered", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=N"}, step{at: 3}, step{at: 6, want: "warm=false"},
			step{at: 7, reload: func(s *Settings) { s.Probes.Fall = 5 }, want: "warm=false main=dial(a1)"},
			step{at: 9, want: "warm=false"},
		)
	})
}

func TestSC4ControlledFailover(t *testing.T) {
	t.Run("T = 4 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N a2=N", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 6, in: "a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 9, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2)",
				logs: []string{"INFO " + MsgVerdict, "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget}},
		)
		if n := f.countLogs("INFO " + MsgHoldStart); n != 0 {
			t.Errorf("a target that reads N was held %d times", n)
		}
	})
	t.Run("a2 not confirmed when a1 leaves ACTIVE", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N"}, step{at: 6},
			step{at: 9, in: "a2=A", want: "a1=NOT_ACTIVE a2=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
			step{at: 12, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
}

func TestSC5ActivityGivenBack(t *testing.T) {
	f := ha(t)
	f.steady("a1=N a2=A")
	f.run(
		step{at: 3, in: "a2=N", want: "a2=ACTIVE* a1=NOT_ACTIVE A=Resolved(a2) main=dial(a2)"},
		step{at: 6, in: "a1=A", want: "a2=ACTIVE* a1=NOT_ACTIVE A=Resolved(a2) main=dial(a2)"},
		step{at: 9, want: "a2=NOT_ACTIVE a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
	)
}

func TestSC6ActiveNodeCrashes(t *testing.T) {
	t.Run("K = 30 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending", lag: 2, want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 6, in: "a1=timeout", lag: 2, want: "a1=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 9, in: "a1=pending", lag: 2, want: "a1=UNKNOWN A=Held(a1,24) main=held(a1,24)",
				logs: []string{"INFO " + MsgHoldStart}},
			step{at: 12, in: "a1=timeout", want: "A=Held(a1,24)"},
			step{at: 15, in: "a1=pending"}, step{at: 18, in: "a1=timeout"},
			step{at: 21, in: "a1=pending", want: "A=Held(a1,24) main=held(a1,24)", decide: "main=held(a1,24)"},
			// From the deadline itself, before the round at 24 is published.
			step{at: 24, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 24, in: "a1=timeout", lag: 2, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)",
				logs: []string{"INFO " + MsgHoldEnd}},
			step{at: 27, in: "a1=pending"}, step{at: 30, in: "a1=timeout"},
			// K + 3 and K + 6.
			step{at: 33, in: "a1=pending a2=A", want: "a2=NOT_ACTIVE main=refuse(signal-lost)"},
			step{at: 36, in: "a1=timeout", want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("a2 confirmed before the hold ends", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
			step{at: 9, in: "a1=pending a2=A", want: "A=Held(a1,24) main=held(a1,24)"},
			step{at: 12, in: "a1=timeout", want: "A=Resolved(a2) main=dial(a2)"},
		)
		if n := f.countLogs("INFO " + MsgSiteResult + "|reason=signal-lost"); n != 0 {
			t.Errorf("the signal-lost row occurred %d times", n)
		}
	})
	t.Run("host up, broker process dead", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// connect refused at once: a suspect from 3, same verdict times.
			step{at: 3, in: "a1=connect", want: "a1=ACTIVE* A=Resolved(a1)"},
			step{at: 6, want: "a1=ACTIVE*"},
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,24)"},
		)
	})
}

func TestSC7ActiveNodeHangs(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending", want: "a1=ACTIVE"},
		step{at: 6, in: "a1=timeout", want: "a1=ACTIVE*"},
		step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
		step{at: 21, in: "a1=timeout", want: "main=held(a1,24)"},
		// No takeover: signal-lost until the operator acts.
		step{at: 24, in: "a1=pending", want: "main=refuse(signal-lost)"},
		step{at: 27, in: "a1=timeout", want: "main=refuse(signal-lost)"},
	)
}

func TestSC8SpoolDown(t *testing.T) {
	// P1 carries no spool field: the activity stays Local Active and
	// nothing changes.
	f := haSteady(t)
	mark := f.logs.Len()
	f.run(step{at: 3, want: steadyHA}, step{at: 6, want: steadyHA}, step{at: 9, want: steadyHA})
	if out := f.logs.String()[mark:]; out != "" {
		t.Errorf("a round without a change logged:\n%s", out)
	}
}

func TestSC9StandbyNodeDown(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a2=pending", want: "a2=NOT_ACTIVE main=dial(a1) mgmt=dial(a2)"},
		step{at: 6, in: "a2=timeout", want: "a2=NOT_ACTIVE mgmt=dial(a2)"},
		step{at: 9, in: "a2=pending", want: "a2=UNKNOWN A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)",
			logs: []string{"INFO " + MsgVerdict}},
	)
}

func TestSC10FailedNodeReturnsAsStandby(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=connect a2=A"}, step{at: 6},
		step{at: 9, want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.sb=- mgmt=refuse(standby-unavailable)"},
		// a1 boots and answers N: NOT_ACTIVE at its first answer.
		step{at: 12, in: "a1=N", want: "a1=NOT_ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2) mgmt=dial(a1)",
			nologs: []string{"INFO " + MsgRouteTarget + "|listener=main"}},
	)
}

func TestSC11BothNodesDown(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending a2=pending", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
		step{at: 6, in: "a1=timeout a2=timeout", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
		step{at: 9, in: "a1=pending a2=pending", want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
		step{at: 21, in: "a1=timeout a2=timeout", want: "A=Held(a1,24)"},
		step{at: 24, in: "a1=pending a2=pending", want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
		// A node that returns active is confirmed after two A samples.
		step{at: 27, in: "a1=A", want: "a1=UNKNOWN main=refuse(signal-lost)"},
		step{at: 30, want: "a1=ACTIVE main=dial(a1)"},
	)
}

func TestSC12BothNodesReportActive(t *testing.T) {
	t.Run("fast SEMP", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			// The ERROR names the held a1 and the deadline 21.
			step{at: 6, want: "a1=ACTIVE a2=ACTIVE A=Held(a1,21,ha-conflict) A.sb=- A.ep=6-21:a1 main=held(a1,21,ha-conflict) mgmt=refuse(standby-unavailable)",
				logs: []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=a1|deadline=" + f.logTime(21)}},
			step{at: 9, want: "A=Held(a1,21,ha-conflict)", nologs: []string{"ERROR", "WARN"}},
			step{at: 18, want: "main=held(a1,21,ha-conflict)", decide: "main=held(a1,21,ha-conflict)"},
			// From 21 by the clock (R24).
			step{at: 21, clock: true, decide: "main=refuse(ha-conflict) mgmt=refuse(standby-unavailable)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) A.prev=- main=refuse(ha-conflict) mgmt=refuse(ha-conflict)",
				logs: []string{"WARN " + MsgConflictRefuse + "|held=a1"}},
			step{at: 24, want: "main=refuse(ha-conflict)", nologs: []string{"WARN", "ERROR"}},
			// When a2 reports N: Resolved(a1) at once.
			step{at: 27, in: "a2=N", want: "a1=ACTIVE a2=ACTIVE* A=Resolved(a1) main=dial(a1)"},
		)
		if got := f.gauge(model.GaugeSiteHAState, "a", "resolved"); got != 1 {
			t.Errorf("site_ha_state resolved = %v", got)
		}
	})
	t.Run("one node slow", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=A", want: "A=Resolved(a1)"},
			// a1's answer is still running: inconclusive. a2 answered A in
			// the round and is resolved at once (H40).
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"ERROR"}},
			// The held target is the node resolved last before the run, a2.
			step{at: 9, in: "a1=A", want: "A=Held(a2,24,ha-conflict) main=held(a2,24,ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=a2"}},
			// Inside the run a pending round is a conflict round.
			step{at: 12, in: "a1=pending", want: "A=Held(a2,24,ha-conflict)"},
			step{at: 21, in: "a1=A", want: "A=Held(a2,24,ha-conflict)"},
			step{at: 24, in: "a1=pending", want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
		)
	})
	t.Run("two slow nodes out of step", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=pending", want: "A=Resolved(a1)"},
			step{at: 6, in: "a1=pending a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 9, in: "a1=A a2=pending", want: "A=Resolved(a1)"},
			// a2 confirmed while a1 is pending: inconclusive, and a2's fresh A
			// resolves it (H40).
			step{at: 12, in: "a1=pending a2=A", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.ep=-"},
			// a1 answered A at 9 and 15, around a2's A at 12: fresh answers.
			// The held target is a2, the node resolved at 12.
			step{at: 15, in: "a1=A a2=pending", want: "A=Held(a2,30,ha-conflict) A.ep=15-30:a2",
				logs: []string{"ERROR " + MsgConflict + "|held=a2"}},
		)
	})
	t.Run("the running answer ends in a failure", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=A"},
			// a2's fresh A is resolved while a1's answer is running (H40).
			step{at: 6, in: "a1=pending", want: "A=Resolved(a2) main=dial(a2)"},
			// No conflict is declared: rule 2 keeps the other node.
			step{at: 9, in: "a1=timeout", want: "a1=ACTIVE* A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"INFO " + MsgRouteTarget + "|listener=main"}},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
}

func TestSC13NeitherNodeReportsActive(t *testing.T) {
	t.Run("ha", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 6, want: "a1=ACTIVE* main=dial(a1)"},
			step{at: 9, want: "a1=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
		)
		if n := f.countLogs("INFO " + MsgHoldStart); n != 0 {
			t.Errorf("a target that reads N was held")
		}
	})
	t.Run("dr", func(t *testing.T) {
		f := newFixture(t, dr22Settings())
		f.steady(steadyDR22)
		f.run(
			// The suspect is dialled while its own VPN reads Up ...
			step{at: 3, in: "a1=N/Up,Standby", want: "a1=ACTIVE* @orders=A/B orders=dial(a1)"},
			// ... and gives vpn-not-up once it does not.
			step{at: 6, in: "a1=N/Down,Down", want: "@orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
			// When it leaves, its readings end and the VPN result takes the
			// site's reason (R21 rule 3).
			step{at: 9, want: "A=Unresolved(none-active) @orders.val=none/Standby @orders=refuse(none-active) orders=refuse(none-active)"},
		)
	})
}

func TestSC14MonitorNodeConfigured(t *testing.T) {
	set := haSettings()
	set.Nodes[1] = node("a", "m")
	t.Run("monitor answers", func(t *testing.T) {
		f := newFixture(t, set)
		f.run(
			step{at: 0, in: "a1=A m=X", want: "m=EXCLUDED",
				logs: []string{"ERROR " + MsgExcluded + "|node=m|role=Monitor"}},
			step{at: 3, want: "a1=ACTIVE m=EXCLUDED A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(starting)",
				nologs: []string{"ERROR"}},
			step{at: 6, want: "mgmt=refuse(standby-unavailable)"},
			// a1 fails over to the unconfigured backup.
			step{at: 9, in: "a1=N", want: "a1=ACTIVE*"}, step{at: 12},
			step{at: 15, want: "a1=NOT_ACTIVE m=EXCLUDED A=Unresolved(none-active) main=refuse(none-active)"},
		)
	})
	t.Run("SEMP never answers on m", func(t *testing.T) {
		f := newFixture(t, set)
		f.run(
			step{at: 0, in: "a1=A m=connect"}, step{at: 3}, step{at: 6},
			step{at: 9, want: "m=UNKNOWN A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)"},
		)
	})
}

func TestSC15SempDownOnActiveNode(t *testing.T) {
	t.Run("a failure at once", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect", want: "a1=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 6, want: "a1=ACTIVE* main=dial(a1)"},
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
			step{at: 21, want: "main=held(a1,24)"},
			step{at: 24, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 24, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			step{at: 27}, step{at: 30, want: "main=refuse(signal-lost)"},
			// SEMP back at E = 30: ACTIVE at E + 6.
			step{at: 33, in: "a1=A", want: "a1=UNKNOWN main=refuse(signal-lost)"},
			step{at: 36, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
		)
	})
	t.Run("timeouts", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// A port that drops packets: pending at 3, a suspect from 6.
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE"},
			step{at: 6, in: "a1=timeout", want: "a1=ACTIVE*"},
			step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24)"},
		)
	})
	t.Run("SEMP back at 17", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 12}, step{at: 15},
			step{at: 18, in: "a1=A", want: "a1=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
			// The second A falls in the round at 21 and ends the hold: no
			// refusal is seen.
			step{at: 21, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)", decide: "main=dial(a1)"},
		)
	})
	t.Run("SEMP back at 20", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 12}, step{at: 15}, step{at: 18},
			step{at: 21, in: "a1=A", want: "A=Held(a1,24)"},
			// Refused from the deadline until the round at 24 is published.
			step{at: 24, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 24, lag: 2, want: "A=Resolved(a1) main=dial(a1)", decide: "main=dial(a1)"},
		)
	})
}

func TestSC16SempDownOnBothNodes(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=auth a2=tls", logs: []string{"ERROR " + MsgOutage + "|a/a1=auth|a/a2=tls"}},
		step{at: 6, nologs: []string{"ERROR"}},
		step{at: 9, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
		step{at: 24, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 1 {
		t.Errorf("semp_outage = %v, want 1", got)
	}
	if !f.store.Snapshot().SempOutage().InForce {
		t.Errorf("the snapshot does not show the outage")
	}
	f.run(
		step{at: 27, in: "a1=A a2=N", want: "main=refuse(signal-lost)", logs: []string{"INFO " + MsgOutageEnd}},
		step{at: 30, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 0 {
		t.Errorf("semp_outage = %v, want 0", got)
	}
}

func TestSC17FailoverWhileSempDownOnBoth(t *testing.T) {
	t.Run("SEMP returns before the hold ends", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=connect"}, step{at: 6},
			step{at: 9, want: "A=Held(a1,24) main=held(a1,24)"}, step{at: 12},
			// The held a1 reads N: the hold ends at once; a2 has one A.
			step{at: 15, in: "a1=N a2=A", want: "a1=NOT_ACTIVE a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			step{at: 18, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("SEMP returns after the hold", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=connect"}, step{at: 6}, step{at: 9}, step{at: 24, want: "main=refuse(signal-lost)"},
			step{at: 30, in: "a1=N a2=A", want: "main=refuse(signal-lost)"},
			step{at: 33, want: "A=Resolved(a2) main=dial(a2)"},
		)
	})
}

func TestSC18CrashWhileSempDownOnBoth(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=connect a2=connect"}, step{at: 6},
		// The crash at C changes no sample: a1 was already U.
		step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24)"},
		step{at: 12, in: "a1=timeout"}, step{at: 21, in: "a1=timeout", want: "main=held(a1,24)"},
		step{at: 24, in: "a1=pending", want: "main=refuse(signal-lost)"},
		// SEMP returns at E = 30: the survivor is confirmed at E + 6.
		step{at: 33, in: "a1=timeout a2=A", want: "a2=UNKNOWN main=refuse(signal-lost)"},
		step{at: 36, in: "a1=pending", want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
	)
}

func TestSC19FailoverWhileSempDownOnActive(t *testing.T) {
	t.Run("the takeover replaces the held a1", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9, want: "A=Held(a1,24)"},
			step{at: 12, in: "a2=A", want: "A=Held(a1,24)"},
			step{at: 15, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("the takeover ends the refusal", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 24, want: "main=refuse(signal-lost)"},
			step{at: 30, in: "a2=A", want: "main=refuse(signal-lost)"},
			step{at: 33, want: "A=Resolved(a2) main=dial(a2)"},
		)
	})
}

func TestSC20FailoverWhileSempDownOnStandby(t *testing.T) {
	steady := func(t *testing.T) *fixture {
		f := ha(t)
		f.steady("a1=A a2=connect")
		f.run(step{at: 1, clock: true, want: "a2=UNKNOWN A=Resolved(a1) main=dial(a1)"})
		return f
	}
	t.Run("controlled", func(t *testing.T) {
		f := steady(t)
		f.run(
			// a1 reads N: dialled as a suspect, not held.
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* main=dial(a1)"}, step{at: 6},
			step{at: 9, want: "a1=NOT_ACTIVE a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			// a2's SEMP returns: confirmed 3 to 6 s later.
			step{at: 12, in: "a2=A", want: "main=refuse(signal-lost)"},
			step{at: 15, want: "A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("a1 crashes", func(t *testing.T) {
		f := steady(t)
		f.run(
			step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
			step{at: 9, in: "a1=pending", want: "A=Held(a1,24) main=held(a1,24)"},
			step{at: 24, in: "a1=timeout", want: "main=refuse(signal-lost)"},
		)
	})
	t.Run("the mate's view does not route", func(t *testing.T) {
		f := steady(t)
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		if !n.Mate.Known || n.Mate.Active || n.Mate.RouterName != "mate-of-a1" {
			t.Errorf("mate view of a1 = %+v", n.Mate)
		}
	})
}

func TestSC21SempSlow(t *testing.T) {
	t.Run("2 to 3 s, node ACTIVE", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE A=Resolved(a1)"},
			step{at: 6, in: "a1=A", want: "a1=ACTIVE"}, step{at: 9, want: "a1=ACTIVE main=dial(a1)"},
		)
	})
	t.Run("2 to 3 s, node not yet ACTIVE", func(t *testing.T) {
		f := ha(t)
		f.steady("a1=N a2=A")
		f.run(
			step{at: 3, in: "a1=N a2=N", want: "a1=NOT_ACTIVE"},
			step{at: 6, in: "a1=A", want: "a1=NOT_ACTIVE"},
			step{at: 9, want: "a1=ACTIVE"},
		)
	})
	t.Run("3 to 5 s, node ACTIVE", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// A every other round: never a suspect, never three non-A samples.
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE"}, step{at: 6, in: "a1=A", want: "a1=ACTIVE"},
			step{at: 9, in: "a1=pending", want: "a1=ACTIVE"}, step{at: 12, in: "a1=A", want: "a1=ACTIVE main=dial(a1)"},
		)
	})
	t.Run("3 to 5 s, node not yet ACTIVE", func(t *testing.T) {
		f := ha(t)
		f.steady("a1=N a2=N")
		f.run(
			step{at: 3, in: "a1=pending", want: "a1=NOT_ACTIVE"}, step{at: 6, in: "a1=A", want: "a1=NOT_ACTIVE"},
			// The count is kept through pending (R10).
			step{at: 9, in: "a1=pending", want: "a1=NOT_ACTIVE"}, step{at: 12, in: "a1=A", want: "a1=ACTIVE main=dial(a1)"},
		)
	})
	t.Run("a failure resets the rise count", func(t *testing.T) {
		f := ha(t)
		f.steady("a1=N a2=N")
		f.run(
			step{at: 3, in: "a1=A"}, step{at: 6, in: "a1=timeout"}, step{at: 9, in: "a1=A", want: "a1=NOT_ACTIVE"},
			// Alternating failure and A: a node not yet ACTIVE never rises.
			step{at: 12, in: "a1=timeout"}, step{at: 15, in: "a1=A", want: "a1=NOT_ACTIVE main=refuse(none-active)"},
		)
	})
	t.Run("alternating failure and A from the start: the route stays signal-lost", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=timeout a2=timeout", want: "main=refuse(starting)"}, step{at: 3, in: "a1=A"},
			step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN main=refuse(signal-lost)"}, step{at: 9, in: "a1=A"},
			step{at: 12, in: "a1=timeout"}, step{at: 15, in: "a1=A", want: "a1=UNKNOWN a2=UNKNOWN main=refuse(signal-lost)"},
		)
	})
	t.Run("alternating failure and A, confirmed node", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=timeout", want: "a1=ACTIVE*"}, step{at: 6, in: "a1=A", want: "a1=ACTIVE"},
			step{at: 9, in: "a1=timeout", want: "a1=ACTIVE*"}, step{at: 12, in: "a1=A", want: "a1=ACTIVE main=dial(a1)"},
		)
	})
	t.Run("a node that dies with answers of 3 to 5 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// pending, U, pending: it leaves ACTIVE at its last A + 9 s (TM2).
			step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout", want: "a1=ACTIVE*"},
			step{at: 9, in: "a1=pending", want: "a1=UNKNOWN"},
		)
	})
	t.Run("controlled failover with answers of 3 to 5 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending a2=pending"}, step{at: 6, in: "a1=N a2=A", want: "a1=ACTIVE* A=Resolved(a1)"},
			step{at: 9, in: "a1=pending a2=pending", want: "a1=NOT_ACTIVE a2=NOT_ACTIVE main=refuse(none-active)"},
			step{at: 12, in: "a1=N a2=A", want: "a2=ACTIVE main=dial(a2)"},
		)
	})
	t.Run("start with answers of 3 to 5 s", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=pending a2=pending", want: "main=refuse(starting)"},
			step{at: 3, in: "a1=A a2=N", want: "main=refuse(starting)"},
			// Warm-up ends after the round at 6: signal-lost until the
			// round at 9.
			step{at: 6, in: "a1=pending a2=pending", want: "warm=false main=refuse(signal-lost)"},
			step{at: 9, in: "a1=A a2=N", want: "a1=ACTIVE main=dial(a1)"},
		)
	})
}

func TestSC22SempSlowerThanTimeout(t *testing.T) {
	// Every request times out: each occupies 5 s, so rounds alternate
	// pending and timeout, as SC15.
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
		step{at: 9, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,24)"},
		step{at: 21, in: "a1=timeout"}, step{at: 24, in: "a1=pending", want: "main=refuse(signal-lost)"},
	)
}

func TestSC23CredentialsRotated(t *testing.T) {
	f := haSteady(t)
	f.run(
		// 401 on every node; the backoff leaves rounds without an attempt,
		// which count as U (R6).
		step{at: 3, in: "a1=auth a2=auth", logs: []string{"ERROR " + MsgOutage}},
		step{at: 6, in: "a1=auth a2=auth"},
		step{at: 9, in: "a1=backoff a2=backoff", want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,24) main=held(a1,24)"},
		step{at: 12, in: "a1=auth a2=auth"}, step{at: 15, in: "a1=backoff a2=backoff"},
		step{at: 24, want: "main=refuse(signal-lost)"},
		// The files are fixed: the next round reads, confirmed 3 to 6 s later.
		step{at: 27, in: "a1=A a2=N", want: "main=refuse(signal-lost)"},
		step{at: 30, want: "A=Resolved(a1) main=dial(a1)"},
	)
}

func TestSC24SempCertificateExpired(t *testing.T) {
	f := haSteady(t)
	f.run(
		// Expiry hits one node first (SC15), then all (SC16).
		step{at: 3, in: "a1=tls"}, step{at: 6},
		step{at: 9, want: "a1=UNKNOWN A=Held(a1,24)", nologs: []string{"ERROR"}},
		step{at: 12, in: "a2=tls", logs: []string{"ERROR " + MsgOutage + "|a/a1=tls|a/a2=tls"}},
		step{at: 24, want: "main=refuse(signal-lost)"},
	)
}

func TestSC27TwoNodesReachOneBroker(t *testing.T) {
	t.Run("from a start", func(t *testing.T) {
		f := ha(t)
		f.run(
			// Both answers report Primary (R18).
			step{at: 0, in: "a1=A a2=AP", want: "main=refuse(starting)", logs: []string{"ERROR " + MsgSameRole + "|site=a"}},
			// Nothing was served before: no held target.
			step{at: 3, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=3-18:- main=refuse(starting)",
				logs: []string{"ERROR " + MsgConflict + "|held=\"" + HeldNone + "\""}},
			step{at: 6, want: "main=refuse(ha-conflict) mgmt=refuse(ha-conflict)"},
			step{at: 18, want: "main=refuse(ha-conflict)"}, step{at: 21, want: "main=refuse(ha-conflict)"},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 0 {
			t.Errorf("WARN logged %d times with nothing held", n)
		}
		if got := f.rec.Counter(model.CounterCrosscheck, "a", "same-role"); got < 1 {
			t.Errorf("crosscheck_total same-role = %v", got)
		}
	})
	t.Run("a reload points a2 at a1", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 1, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "a1.example" }, want: "a2=UNKNOWN A=Resolved(a1) main=dial(a1)"},
			step{at: 3, in: "a2=AP", want: "A=Resolved(a1)"},
			// A conflict that a reload causes but a round detects is held
			// like any other.
			step{at: 6, want: "A=Held(a1,21,ha-conflict) main=held(a1,21,ha-conflict)"},
			step{at: 21, want: "main=refuse(ha-conflict)"},
		)
	})
}

func TestSC28ProxyCutOffFromOneNode(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
		step{at: 9, in: "a1=pending", want: "A=Held(a1,24) main=held(a1,24)"},
		step{at: 24, in: "a1=timeout", want: "main=refuse(signal-lost)"},
		// a2 never takes over: for as long as the path is cut.
		step{at: 27, in: "a1=pending", want: "a2=NOT_ACTIVE main=refuse(signal-lost)"},
		step{at: 60, in: "a1=timeout", want: "main=refuse(signal-lost)"},
	)
}

func TestSC29ProxyCutOffFromEveryBroker(t *testing.T) {
	t.Run("ha", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending a2=pending"}, step{at: 6, in: "a1=timeout a2=timeout"},
			step{at: 9, in: "a1=pending a2=pending", want: "A=Held(a1,24)"},
			step{at: 24, want: "main=refuse(signal-lost)"},
		)
	})
	t.Run("dr", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady(steadyDR11)
		f.run(
			step{at: 3, in: "a1=pending b1=pending"}, step{at: 6, in: "a1=timeout b1=timeout"},
			// The VPN readings end at the same time as the hold (R29).
			step{at: 9, in: "a1=pending b1=pending",
				want: "A=Held(a1,24) B=Held(b1,24) @orders.val=Up~24/Standby~24 orders=held(a1,24) audit=held(b1,24)"},
			step{at: 24, clock: true, decide: "orders=refuse(signal-lost) audit=refuse(signal-lost)"},
			step{at: 24, in: "a1=timeout b1=timeout", want: "@orders.val=none/none orders=refuse(signal-lost) audit=refuse(signal-lost)"},
		)
	})
}

func TestSC30DNSFailure(t *testing.T) {
	t.Run("last good addresses stay", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, want: steadyHA}, step{at: 6, want: steadyHA})
	})
	t.Run("a name never resolved at start", func(t *testing.T) {
		f := ha(t)
		f.run(
			// The node has no address: its requests fail and it stays
			// UNKNOWN; nothing to hold at start.
			step{at: 0, in: "a1=connect a2=N"}, step{at: 3},
			step{at: 6, want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
		)
	})
}
