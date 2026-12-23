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

// haSteadyFall is haSteady with a `fall` other than the default of 2, for the
// sequences that the defaults do not reach: a node that stays ACTIVE through
// two rounds without an A (scenarios.md R10, R13 rule 1).
func haSteadyFall(t *testing.T, fall int) *fixture {
	t.Helper()
	set := haSettings()
	set.Probes.Fall = fall
	f := newFixture(t, set)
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
			// Warm-up is over with the second round: the proxy is ready.
			step{at: 3, lag: 2, want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1) warm=false"},
			step{at: 6, lag: 2, want: "main=dial(a1) warm=false"},
		)
	})
	t.Run("active node dead at start", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=pending a2=N", want: "main=refuse(starting)"},
			// Nothing to hold: signal-lost after warm-up.
			step{at: 3, in: "a1=timeout", want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost) warm=false"},
			step{at: 6, want: "main=refuse(signal-lost)"},
		)
	})
	t.Run("SEMP failing at start", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=connect a2=connect", want: "main=refuse(starting)"},
			step{at: 3, want: "a1=UNKNOWN a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost) warm=false"},
			// SEMP answers: then TM1.
			step{at: 6, in: "a1=A a2=N", want: "a1=UNKNOWN main=refuse(signal-lost)"},
			step{at: 9, want: "a1=ACTIVE main=dial(a1)"},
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
			step{at: 3, in: "a1=connect"},
			step{at: 6, want: "A=Held(a1,21) main=held(a1,21)"},
			// A running hold of R14 ends at start + the new value.
			step{at: 7, reload: func(s *Settings) { s.Resolution.Hold = 30 * sec }, want: "A=Held(a1,36) main=held(a1,36)"},
			step{at: 9, want: "A=Held(a1,36)"},
			step{at: 10, reload: func(s *Settings) { s.Resolution.Hold = 4 * sec },
				want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			// A hold that has ended is not revived by a longer hold.
			step{at: 11, reload: func(s *Settings) { s.Resolution.Hold = 60 * sec }, want: "A=Unresolved(signal-lost)"},
			step{at: 12, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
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
		// The round applied first after the reload was asked before it: its
		// replies say nothing about the added VPN. That is no reading and
		// not an absence, so nothing blames the SEMP user (SC60).
		h := newFixture(t, dr11Settings())
		h.steady("a1=A/Up,Standby b1=A/Standby,Up")
		h.run(
			step{at: 1, reload: add, want: "billing=refuse(starting)"},
			step{at: 3, in: "a1=A/Up,Standby,~ b1=A/Standby,Up,~",
				want:   "@billing.val=none/none @billing=refuse(signal-lost) @billing.absent=false billing=refuse(signal-lost) orders=dial(a1) audit=dial(b1)",
				nologs: []string{"ERROR"}},
		)
		if got := h.gauge(model.GaugeVPNAbsent, "billing"); got != 0 {
			t.Errorf("vpn_absent of a VPN that no reply was asked about = %v, want 0", got)
		}
		// The next round asks about it.
		h.run(step{at: 6, in: "a1=A/Up,Standby,Up b1=A/Standby,Up,Standby", want: "@billing=A/B @billing.absent=false billing=dial(a1)"})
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
			step{at: 0, in: "a1=A a2=N", want: "warm=true"}, step{at: 3, want: "warm=false"},
			// Five rounds of warm-up if it were entered again.
			step{at: 4, reload: func(s *Settings) { s.Probes.Fall = 5 }, want: "warm=false main=dial(a1)"},
			step{at: 6, want: "warm=false"},
		)
	})
}

func TestSC4ControlledFailover(t *testing.T) {
	t.Run("T = 4 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// The fall tolerance: a1 reads N and is the target for one round.
			step{at: 3, in: "a1=N a2=N", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			// a2 is not confirmed when a1 leaves ACTIVE: none-active, no hold.
			step{at: 6, in: "a2=A", want: "a1=NOT_ACTIVE a2=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
			step{at: 9, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2)",
				logs: []string{"INFO " + MsgVerdict, "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget}},
		)
		if n := f.countLogs("INFO " + MsgHoldStart); n != 0 {
			t.Errorf("a target that reads N was held %d times", n)
		}
	})
	t.Run("a takeover before the first round after the release", func(t *testing.T) {
		// a2 is confirmed in the round in which a1 leaves ACTIVE: nothing
		// is refused.
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 6, want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2)"},
		)
		if n := f.countLogs("INFO " + MsgSiteResult + "|result=Unresolved"); n != 0 {
			t.Errorf("the site was refused %d times", n)
		}
	})
}

func TestSC5ActivityGivenBack(t *testing.T) {
	f := ha(t)
	f.steady("a1=N a2=A")
	f.run(
		step{at: 3, in: "a2=N", want: "a2=ACTIVE* a1=NOT_ACTIVE A=Resolved(a2) main=dial(a2)"},
		step{at: 6, in: "a1=A", want: "a2=NOT_ACTIVE a1=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
		step{at: 9, want: "a2=NOT_ACTIVE a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
	)
}

func TestSC6ActiveNodeCrashes(t *testing.T) {
	t.Run("K = 30 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// The requests to the dead host run to the 3 s timeout: pending
			// at 3, which keeps a1's latest A, then the timeout of the request
			// before in every round. a1 is never a suspect.
			step{at: 3, in: "a1=pending", lag: 2, want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 6, in: "a1=timeout", lag: 2, want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)",
				logs: []string{"INFO " + MsgHoldStart}},
			step{at: 9, want: "A=Held(a1,21)"}, step{at: 12}, step{at: 15},
			step{at: 18, want: "A=Held(a1,21) main=held(a1,21)", decide: "main=held(a1,21)"},
			// From the deadline itself, before the round at 21 is published.
			step{at: 21, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 21, lag: 2, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)",
				logs: []string{"INFO " + MsgHoldEnd}},
			step{at: 24}, step{at: 27}, step{at: 30},
			// K + 3 and K + 6.
			step{at: 33, in: "a2=A", want: "a2=NOT_ACTIVE main=refuse(signal-lost)"},
			step{at: 36, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("a2 confirmed before the hold ends", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			step{at: 6, in: "a1=timeout a2=A", want: "A=Held(a1,21) main=held(a1,21)"},
			step{at: 9, want: "A=Resolved(a2) main=dial(a2)"},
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
			step{at: 6, want: "a1=UNKNOWN A=Held(a1,21)"},
		)
	})
}

func TestSC7ActiveNodeHangs(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending", want: "a1=ACTIVE"},
		step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
		step{at: 18, want: "main=held(a1,21)"},
		// No takeover: signal-lost until the operator acts.
		step{at: 21, want: "main=refuse(signal-lost)"},
		step{at: 24, want: "main=refuse(signal-lost)"},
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
		step{at: 6, in: "a2=timeout", want: "a2=UNKNOWN A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)",
			logs: []string{"INFO " + MsgVerdict}},
	)
}

func TestSC10FailedNodeReturnsAsStandby(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=connect a2=A"},
		step{at: 6, want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.sb=- mgmt=refuse(standby-unavailable)"},
		// a1 boots and answers N: NOT_ACTIVE at its first answer.
		step{at: 9, in: "a1=N", want: "a1=NOT_ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2) mgmt=dial(a1)",
			nologs: []string{"INFO " + MsgRouteTarget + "|listener=main"}},
	)
}

func TestSC11BothNodesDown(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending a2=pending", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
		step{at: 6, in: "a1=timeout a2=timeout", want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
		step{at: 18, want: "A=Held(a1,21)"},
		step{at: 21, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
		// A node that returns active is confirmed after two A samples.
		step{at: 24, in: "a1=A", want: "a1=UNKNOWN main=refuse(signal-lost)"},
		step{at: 27, want: "a1=ACTIVE main=dial(a1)"},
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
			step{at: 3, in: "a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1)"},
			// a2 confirmed in a1's first slow round: inconclusive, and a2's
			// fresh A resolves it (H40).
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.ep=-"},
			// The round at 9 is a2's own first slow round. a1 answered A at 3
			// and 9, around a2's A at 6: fresh answers. The held target is a2,
			// the node resolved at 6: no flip back to a1.
			step{at: 9, in: "a1=A a2=pending", want: "A=Held(a2,24,ha-conflict) A.ep=9-24:a2 main=held(a2,24,ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|held=a2"}},
		)
	})
	t.Run("the running answer ends in a failure", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=A"},
			// a2's fresh A is resolved while a1's answer is running (H40).
			step{at: 6, in: "a1=pending", want: "A=Resolved(a2) main=dial(a2)"},
			// No conflict is declared: rule 2 keeps the other node. a1 leaves
			// ACTIVE on its second miss, with no hold: it is not the target.
			step{at: 9, in: "a1=timeout", want: "a1=UNKNOWN A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"INFO " + MsgRouteTarget + "|listener=main", "INFO " + MsgHoldStart}},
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
			// The target for one round as a suspect (R13 rule 3), never held.
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 6, want: "a1=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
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
			// When it leaves, its readings end and the VPN result takes the
			// site's reason (R21 rule 3).
			step{at: 6, want: "A=Unresolved(none-active) @orders.val=none/Standby @orders=refuse(none-active) orders=refuse(none-active)"},
		)
		g := newFixture(t, dr22Settings())
		g.steady(steadyDR22)
		g.run(
			// ... and gives vpn-not-up once it does not.
			step{at: 3, in: "a1=N/Down,Down", want: "a1=ACTIVE* @orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
			step{at: 6, want: "A=Unresolved(none-active) @orders=refuse(none-active) orders=refuse(none-active)"},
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
			step{at: 3, want: "a1=ACTIVE m=EXCLUDED A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)",
				nologs: []string{"ERROR"}},
			// a1 fails over to the unconfigured backup: NOT_ACTIVE after two
			// rounds.
			step{at: 6, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1)"},
			step{at: 9, want: "a1=NOT_ACTIVE m=EXCLUDED A=Unresolved(none-active) main=refuse(none-active)"},
		)
	})
	t.Run("SEMP never answers on m", func(t *testing.T) {
		f := newFixture(t, set)
		f.run(
			step{at: 0, in: "a1=A m=connect"},
			step{at: 3, want: "m=UNKNOWN A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)"},
			step{at: 6, want: "m=UNKNOWN A=Resolved(a1) A.sb=- main=dial(a1) mgmt=refuse(standby-unavailable)"},
		)
	})
}

func TestSC15SempDownOnActiveNode(t *testing.T) {
	t.Run("a failure at once", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect", want: "a1=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 6, want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
			step{at: 18, want: "main=held(a1,21)"},
			step{at: 21, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 21, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			step{at: 24}, step{at: 27}, step{at: 30, want: "main=refuse(signal-lost)"},
			// SEMP back at E = 30: ACTIVE at E + 6.
			step{at: 33, in: "a1=A", want: "a1=UNKNOWN main=refuse(signal-lost)"},
			step{at: 36, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
		)
	})
	t.Run("timeouts", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// A port that drops packets: pending at 3, which keeps a1's latest
			// A (not a suspect); the timeout counted at 6 is the second miss.
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE A=Resolved(a1)"},
			step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21)"},
		)
	})
	t.Run("SEMP back at 14", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 12},
			step{at: 15, in: "a1=A", want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
			// The second A falls in the round at 18 and ends the hold: no
			// refusal is seen.
			step{at: 18, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)", decide: "main=dial(a1)"},
		)
		if n := f.countLogs("INFO " + MsgSiteResult + "|result=Unresolved"); n != 0 {
			t.Errorf("the site was refused %d times", n)
		}
	})
	t.Run("SEMP back at 17", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 12}, step{at: 15},
			step{at: 18, in: "a1=A", want: "A=Held(a1,21)"},
			// Refused from the deadline until the round at 21 is published.
			step{at: 21, clock: true, decide: "main=refuse(signal-lost)"},
			step{at: 21, lag: 2, want: "A=Resolved(a1) main=dial(a1)", decide: "main=dial(a1)"},
		)
	})
	t.Run("SEMP back at 20", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 9}, step{at: 12}, step{at: 15}, step{at: 18},
			// Refused from 21 until the round at 24 is published.
			step{at: 21, in: "a1=A", want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			step{at: 24, lag: 2, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)", decide: "main=dial(a1)"},
		)
	})
}

func TestSC16SempDownOnBothNodes(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=auth a2=tls", logs: []string{"ERROR " + MsgOutage + "|a/a1=auth|a/a2=tls"}},
		step{at: 6, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21) main=held(a1,21)", nologs: []string{"ERROR"}},
		step{at: 21, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 1 {
		t.Errorf("semp_outage = %v, want 1", got)
	}
	if !f.store.Snapshot().SempOutage().InForce {
		t.Errorf("the snapshot does not show the outage")
	}
	f.run(
		step{at: 24, in: "a1=A a2=N", want: "main=refuse(signal-lost)", logs: []string{"INFO " + MsgOutageEnd}},
		step{at: 27, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 0 {
		t.Errorf("semp_outage = %v, want 0", got)
	}
}

// TestR18ReloadDoesNotEndASempOutage: a reload that changes a node's identity
// clears that node's last result, and only an answer ends semp-outage (design
// 4.11), so neither the reload nor a request still running does.
func TestR18ReloadDoesNotEndASempOutage(t *testing.T) {
	f := haSteady(t)
	quiet := []string{"INFO " + MsgOutageEnd, "ERROR " + MsgOutage}
	f.run(
		step{at: 3, in: "a1=timeout a2=timeout", logs: []string{"ERROR " + MsgOutage + "|a/a1=timeout|a/a2=timeout"}},
		step{at: 4, reload: func(s *Settings) {
			s.Nodes[0].Host = "other.example"
			s.Nodes[1].ProbeHost = "probe.example"
		}, nologs: quiet},
		step{at: 6, in: "a1=pending a2=pending", nologs: quiet},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 1 || !f.store.Snapshot().SempOutage().InForce {
		t.Errorf("semp_outage = %v, in force %v; no node has answered yet", got, f.store.Snapshot().SempOutage().InForce)
	}
	f.run(
		step{at: 9, in: "a1=timeout a2=timeout", nologs: quiet},
		step{at: 12, in: "a1=A", logs: []string{"INFO " + MsgOutageEnd}},
	)
	if got := f.gauge(model.GaugeSempOutage); got != 0 {
		t.Errorf("semp_outage = %v after an answer, want 0", got)
	}
}

func TestSC17FailoverWhileSempDownOnBoth(t *testing.T) {
	t.Run("SEMP returns before the hold ends", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=connect"},
			step{at: 6, want: "A=Held(a1,21) main=held(a1,21)"}, step{at: 9},
			// The held a1 reads N: the hold ends at once; a2 has one A.
			step{at: 12, in: "a1=N a2=A", want: "a1=NOT_ACTIVE a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			step{at: 15, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("SEMP returns after the hold", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=connect"}, step{at: 6}, step{at: 21, want: "main=refuse(signal-lost)"},
			step{at: 27, in: "a1=N a2=A", want: "main=refuse(signal-lost)"},
			step{at: 30, want: "A=Resolved(a2) main=dial(a2)"},
		)
	})
}

func TestSC18CrashWhileSempDownOnBoth(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=connect a2=connect"},
		// The crash at C changes no sample: a1 was already U.
		step{at: 6, in: "a1=pending", want: "a1=UNKNOWN A=Held(a1,21)"},
		step{at: 9, in: "a1=timeout"}, step{at: 18, want: "main=held(a1,21)"},
		step{at: 21, want: "main=refuse(signal-lost)"},
		// SEMP returns at E = 30: the survivor is confirmed at E + 6.
		step{at: 33, in: "a2=A", want: "a2=UNKNOWN main=refuse(signal-lost)"},
		step{at: 36, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
	)
}

func TestSC19FailoverWhileSempDownOnActive(t *testing.T) {
	t.Run("the takeover replaces the held a1", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21)"},
			step{at: 9, in: "a2=A", want: "A=Held(a1,21)"},
			step{at: 12, want: "a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("the takeover ends the refusal", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6}, step{at: 21, want: "main=refuse(signal-lost)"},
			step{at: 27, in: "a2=A", want: "main=refuse(signal-lost)"},
			step{at: 30, want: "A=Resolved(a2) main=dial(a2)"},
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
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* main=dial(a1)"},
			step{at: 6, want: "a1=NOT_ACTIVE a2=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"},
			// a2's SEMP returns: confirmed 3 to 6 s later.
			step{at: 9, in: "a2=A", want: "main=refuse(signal-lost)"},
			step{at: 12, want: "A=Resolved(a2) main=dial(a2)"},
		)
	})
	t.Run("a1 crashes", func(t *testing.T) {
		f := steady(t)
		f.run(
			step{at: 3, in: "a1=pending"},
			step{at: 6, in: "a1=timeout", want: "A=Held(a1,21) main=held(a1,21)"},
			step{at: 21, want: "main=refuse(signal-lost)"},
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
		// One pending round, then A every round, one round late. A request
		// that times out before one that answers within 2 s gives the same
		// samples: the timeout is not counted.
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
	t.Run("a timed-out request, then answers of 2 to 3 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// Two misses: UNKNOWN for two rounds. The target is held
			// meanwhile, so nothing is refused.
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE A=Resolved(a1)"},
			step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
			step{at: 9, in: "a1=A", want: "a1=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
			step{at: 12, want: "a1=ACTIVE A=Resolved(a1) main=dial(a1)"},
		)
		if n := f.countLogs("INFO " + MsgSiteResult + "|result=Unresolved"); n != 0 {
			t.Errorf("the site was refused %d times", n)
		}
	})
	t.Run("requests that alternately time out and answer within 2 s, node ACTIVE", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// pending, A, pending, A: never a suspect, never two misses in a
			// row.
			step{at: 3, in: "a1=pending", want: "a1=ACTIVE"}, step{at: 6, in: "a1=A", want: "a1=ACTIVE"},
			step{at: 9, in: "a1=pending", want: "a1=ACTIVE"}, step{at: 12, in: "a1=A", want: "a1=ACTIVE main=dial(a1)"},
		)
	})
	t.Run("requests that alternately time out and answer within 2 s, node not yet ACTIVE", func(t *testing.T) {
		f := ha(t)
		f.steady("a1=N a2=N")
		f.run(
			step{at: 3, in: "a1=pending", want: "a1=NOT_ACTIVE"}, step{at: 6, in: "a1=A", want: "a1=NOT_ACTIVE"},
			// The count is kept through pending: it rises at its second A
			// (R10).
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
	t.Run("a node that dies with answers of 2 to 3 s", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// The last A counts one round late, at 3. The timeout of the
			// request that was running at the death counts at 6 and the next
			// at 9: it leaves ACTIVE at its last A + 6 s (TM2).
			step{at: 3, want: "a1=ACTIVE"}, step{at: 6, in: "a1=timeout", want: "a1=ACTIVE* A=Resolved(a1)"},
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,24)"},
		)
	})
	t.Run("controlled failover with answers of 2 to 3 s", func(t *testing.T) {
		// SC4 with every answer one round late: a1's last A counts at 3,
		// and a2, which takes over at 4, reads A from the round at 9.
		f := haSteady(t)
		f.run(
			step{at: 3, want: "a1=ACTIVE A=Resolved(a1)"}, step{at: 6, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1)"},
			step{at: 9, in: "a2=A", want: "a1=NOT_ACTIVE a2=NOT_ACTIVE main=refuse(none-active)"},
			step{at: 12, want: "a2=ACTIVE main=dial(a2)"},
		)
	})
	t.Run("start with answers of 2 to 3 s", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=pending a2=pending", want: "main=refuse(starting)"},
			// Warm-up ends with the round at 3: signal-lost until the round
			// at 6 is published.
			step{at: 3, in: "a1=A a2=N", lag: 2, want: "warm=false a1=UNKNOWN main=refuse(signal-lost)"},
			step{at: 6, lag: 2, want: "a1=ACTIVE main=dial(a1)"},
		)
	})
}

func TestSC22SempSlowerThanTimeout(t *testing.T) {
	// Every request times out: each occupies 3 s and ends at the next tick,
	// so the first round is pending and every round after it counts the
	// timeout of the request before, as SC15.
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending", want: "a1=ACTIVE"},
		step{at: 6, in: "a1=timeout", want: "a1=UNKNOWN A=Held(a1,21)"},
		step{at: 18, want: "main=held(a1,21)"}, step{at: 21, want: "main=refuse(signal-lost)"},
	)
}

func TestSC23CredentialsRotated(t *testing.T) {
	f := haSteady(t)
	f.run(
		// 401 on every node; the backoff leaves rounds without an attempt,
		// which count as U (R6).
		step{at: 3, in: "a1=auth a2=auth", logs: []string{"ERROR " + MsgOutage}},
		step{at: 6, in: "a1=auth a2=auth", want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21) main=held(a1,21)"},
		step{at: 9, in: "a1=backoff a2=backoff"},
		step{at: 12, in: "a1=auth a2=auth"}, step{at: 15, in: "a1=backoff a2=backoff"}, step{at: 18},
		step{at: 21, want: "main=refuse(signal-lost)"},
		// The files are fixed: the next round reads, confirmed 3 to 6 s later.
		step{at: 24, in: "a1=A a2=N", want: "main=refuse(signal-lost)"},
		step{at: 27, want: "A=Resolved(a1) main=dial(a1)"},
	)
}

func TestSC24SempCertificateExpired(t *testing.T) {
	f := haSteady(t)
	f.run(
		// Expiry hits one node first (SC15), then all (SC16).
		step{at: 3, in: "a1=tls"},
		step{at: 6, want: "a1=UNKNOWN A=Held(a1,21)", nologs: []string{"ERROR"}},
		step{at: 9, in: "a2=tls", logs: []string{"ERROR " + MsgOutage + "|a/a1=tls|a/a2=tls"}},
		step{at: 21, want: "main=refuse(signal-lost)"},
	)
}

func TestSC27TwoNodesReachOneBroker(t *testing.T) {
	t.Run("from a start", func(t *testing.T) {
		f := ha(t)
		f.run(
			// Both answers report Primary (R18).
			step{at: 0, in: "a1=A a2=AP", want: "main=refuse(starting)", logs: []string{"ERROR " + MsgSameRole + "|site=a"}},
			// Nothing was served before: no held target. ha-conflict at once,
			// after the starting of warm-up.
			step{at: 3, want: "a1=ACTIVE a2=ACTIVE A=Unresolved(ha-conflict) A.ep=3-18:- main=refuse(ha-conflict) mgmt=refuse(ha-conflict) warm=false",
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
			// The changed a2 makes a new pair, which loses the mark of R30
			// point 2.
			step{at: 1, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "a1.example" }, want: "a2=UNKNOWN A=Resolved(a1) A.seen=false main=dial(a1)"},
			step{at: 3, in: "a2=AP", want: "A=Resolved(a1) A.seen=false"},
			// A conflict that a reload causes and a round detects: the new
			// a2 was never seen as not active beside a1, so nothing is held
			// (R30 points 2 and 6, H41).
			step{at: 6, want: "A=Unresolved(ha-conflict) A.ep=6-21:- main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|site=a|held=\"" + HeldNotSettled + "\""}},
			step{at: 21, want: "main=refuse(ha-conflict)", nologs: []string{"WARN"}},
		)
	})
}

func TestSC28ProxyCutOffFromOneNode(t *testing.T) {
	f := haSteady(t)
	f.run(
		step{at: 3, in: "a1=pending"},
		step{at: 6, in: "a1=timeout", want: "A=Held(a1,21) main=held(a1,21)"},
		step{at: 21, want: "main=refuse(signal-lost)"},
		// a2 never takes over: for as long as the path is cut.
		step{at: 24, want: "a2=NOT_ACTIVE main=refuse(signal-lost)"},
		step{at: 60, want: "main=refuse(signal-lost)"},
	)
}

func TestSC29ProxyCutOffFromEveryBroker(t *testing.T) {
	t.Run("ha", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=pending a2=pending"},
			step{at: 6, in: "a1=timeout a2=timeout", want: "A=Held(a1,21)"},
			step{at: 21, want: "main=refuse(signal-lost)"},
		)
	})
	t.Run("dr", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady(steadyDR11)
		f.run(
			step{at: 3, in: "a1=pending b1=pending"},
			// The VPN readings end at the same time as the hold (R29).
			step{at: 6, in: "a1=timeout b1=timeout",
				want: "A=Held(a1,21) B=Held(b1,21) @orders.val=Up~21/Standby~21 orders=held(a1,21) audit=held(b1,21)"},
			step{at: 18, want: "orders=held(a1,21) audit=held(b1,21)"},
			step{at: 21, clock: true, decide: "orders=refuse(signal-lost) audit=refuse(signal-lost)"},
			step{at: 21, want: "@orders.val=none/none orders=refuse(signal-lost) audit=refuse(signal-lost)"},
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
			step{at: 0, in: "a1=connect a2=N", want: "main=refuse(starting)"},
			step{at: 3, want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost) warm=false"},
		)
	})
}
