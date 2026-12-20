package state

import (
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The fresh-answer rule of H38 (R13 rule 1, E48), the fresh answerer of H40
// (E62) and the episode of the conflict hold (R30, E41 to E46) through the
// store, in the sequences the work order names. The other sequences of the
// rule are in TestR13/rule1, TestR30ConflictHold, TestSC12, TestSC64, TestSC66
// to TestSC70 and TestSC71.

func TestR13Rule1FreshAnswers(t *testing.T) {
	t.Run("E48: an inconclusive round keeps a Held with its deadline", func(t *testing.T) {
		// A constructed state: from round sequences the result that stands
		// in a round with both answers running is always Resolved, and such
		// a round needs a `fall` of 3 or more (set here, not the default):
		// at fall 2 a second round without an answer takes a node out of
		// ACTIVE.
		a, b := activeA(), activeA()
		a.Sample, b.Sample = samplePending(), samplePending()
		in := SiteInput{Nodes: two(a, b), Tick: ts(6), Hold: 15 * sec, Fall: 3}
		in.Last, in.HasLast, in.Previous = model.HeldResult("a1", ts(9), model.ReasonSignalLost), true, "a1"
		out := ResolveSite(in)
		if !sameSiteResult(out.Result, model.HeldResult("a1", ts(9), model.ReasonSignalLost)) || !out.Inconclusive || out.Conflict {
			t.Errorf("outcome %+v, want Held(a1, 9, signal-lost) kept by an inconclusive round", out)
		}
		// One fresh A beside a running answer replaces it (H40).
		in.Nodes[1].Sample = sampleA()
		out = ResolveSite(in)
		if !sameSiteResult(out.Result, model.ResolvedResult("a2")) || !out.Inconclusive || out.Conflict || out.Previous != "a2" {
			t.Errorf("outcome %+v, want Resolved(a2) by the fresh answerer", out)
		}
	})
	// Through the store the answer that is running in an H40 round is always
	// the target's: the other node became ACTIVE on an A, and that round
	// either made it the target or was a conflict round.
	h40 := func(t *testing.T) *fixture {
		t.Helper()
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A", want: "a2=NOT_ACTIVE A=Resolved(a1) A.sb=a2 main=dial(a1) mgmt=dial(a2)"},
			// a2 is confirmed on a fresh A while the answer of the target a1
			// is running: positive confirmation wins, a2 is dialled at once.
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.prev=a2 A.sb=- A.ep=- main=dial(a2) mgmt=refuse(standby-unavailable)",
				decide: "main=dial(a2)",
				logs:   []string{"INFO " + MsgSiteResult + "|site=a|node=a2|state=resolved", "INFO " + MsgRouteTarget + "|listener=main|from=a/a1|to=a/a2"},
				nologs: []string{"ERROR", "WARN", "INFO " + MsgHoldStart}},
		)
		// The round is still marked, with the node whose answer was running.
		s, _ := f.store.Snapshot().Site("a")
		if !s.Inconclusive || len(s.InconclusiveNodes) != 1 || s.InconclusiveNodes[0] != "a1" {
			t.Fatalf("mark %v %v, want inconclusive with a1 running", s.Inconclusive, s.InconclusiveNodes)
		}
		// The first dial in the steady state and the change to a2.
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 2 {
			t.Fatalf("route_target_changes_total = %v, want 2", got)
		}
		return f
	}
	t.Run("H40: the late answer is A: the conflict holds the fresh answerer", func(t *testing.T) {
		f := h40(t)
		f.run(
			// Fresh answers from both: the held target is the node of the
			// result published last before the run, which is a2 (R30 point 2).
			step{at: 9, in: "a1=A", want: "A=Held(a2,24,ha-conflict) A.ep=9-24:a2 A.prev=a2 main=held(a2,24,ha-conflict)",
				logs:   []string{"ERROR " + MsgConflict + "|kind=ha-conflict|site=a|held=a2|deadline=" + f.logTime(24)},
				nologs: []string{"INFO " + MsgRouteTarget + "|listener=main"}},
			step{at: 21, want: "main=held(a2,24,ha-conflict)"},
			step{at: 24, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)", logs: []string{"WARN " + MsgConflictRefuse + "|held=a2"}},
		)
	})
	t.Run("H40: the late answer is a failure: rule 2 keeps the fresh answerer", func(t *testing.T) {
		f := h40(t)
		f.run(
			// The timeout is a1's second miss. a1 is not the target when it
			// leaves ACTIVE: nothing is held.
			step{at: 9, in: "a1=timeout", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"ERROR", "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget + "|listener=main", "INFO " + MsgHoldStart}},
			step{at: 12, want: "a1=UNKNOWN A=Resolved(a2) main=dial(a2)", nologs: []string{"INFO " + MsgHoldStart}},
		)
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s, want none", got)
		}
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
	t.Run("H40: the late answer is N: rule 2 keeps the fresh answerer", func(t *testing.T) {
		f := h40(t)
		f.run(
			// a1 leaves ACTIVE on its second sample without an A (pending,
			// then N) and is the standby node from then.
			step{at: 9, in: "a1=N", want: "a1=NOT_ACTIVE a2=ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2) mgmt=dial(a1)",
				nologs: []string{"ERROR", "INFO " + MsgRouteTarget + "|listener=main"}},
			step{at: 12, want: "a1=NOT_ACTIVE A=Resolved(a2) A.sb=a1 main=dial(a2) mgmt=dial(a1)"},
		)
	})
	t.Run("H40: a ticker restart at the defaults: the second pending round is a1's second miss", func(t *testing.T) {
		f := h40(t)
		f.run(
			// The reload restarts the ticker at its commit: a1's request of 6
			// is still running at 8.5 and a2's of 8.5 has not answered (E38).
			// a1 leaves ACTIVE, so the round is not inconclusive: rule 2.
			step{at: 8.5, reload: func(s *Settings) { s.Probes.Rise = 3 }, want: "A=Resolved(a2)"},
			step{at: 8.5, in: "a1=pending a2=pending", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"ERROR", "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget, "INFO " + MsgHoldStart}},
		)
		if s, _ := f.store.Snapshot().Site("a"); s.Inconclusive {
			t.Errorf("the round is marked inconclusive with %v", s.InconclusiveNodes)
		}
	})
	t.Run("H40: both answers running across a ticker restart: the last result stands", func(t *testing.T) {
		// fall: 3 is set here, not the default: a1 stays ACTIVE through two
		// pending rounds in a row.
		f := haSteadyFall(t, 3)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// The reload restarts the ticker at its commit: a1's request of 6
			// is still running at 8.5 and a2's of 8.5 has not answered (E38).
			step{at: 8.5, reload: func(s *Settings) { s.Probes.Rise = 3 }, want: "A=Resolved(a2)"},
			step{at: 8.5, in: "a1=pending a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.ep=- main=dial(a2)",
				nologs: []string{"ERROR", "INFO " + MsgSiteResult, "INFO " + MsgRouteTarget}},
		)
		s, _ := f.store.Snapshot().Site("a")
		if !s.Inconclusive || len(s.InconclusiveNodes) != 2 {
			t.Errorf("mark %v %v, want inconclusive with both answers running", s.Inconclusive, s.InconclusiveNodes)
		}
		// Both answers arrive as A: the conflict holds a2.
		f.run(step{at: 11.5, in: "a1=A a2=A", want: "A=Held(a2,26.5,ha-conflict) main=held(a2,26.5,ha-conflict)"})
	})
	t.Run("H40, E62 with a fall of 3: the target goes silent while the other node reads A, then N", func(t *testing.T) {
		// SC71 with fall: 3 set (not the default; TestSC71 replays the
		// defaults), where both nodes are suspects for a round. Before H40 a1
		// stayed the target at 6 and a2, a lone suspect at 12 that had never
		// been the target, was resolved by rule 3. Now a2 is the target from
		// 6 and rules 4 and 3 keep it while it is a suspect.
		f := haSteadyFall(t, 3)
		f.run(
			step{at: 3, in: "a1=A a2=A", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.prev=a2 main=dial(a2)"},
			// Two suspects: the previous target (R13 rule 4).
			step{at: 9, in: "a1=timeout a2=N", want: "a1=ACTIVE* a2=ACTIVE* A=Resolved(a2) main=dial(a2)"},
			// a1 leaves ACTIVE unread and starts no hold: it is not the target
			// (R14). The lone suspect a2 is the previous target (rule 3).
			step{at: 12, want: "a1=UNKNOWN a2=ACTIVE* A=Resolved(a2) A.sb=- main=dial(a2) mgmt=refuse(standby-unavailable)",
				nologs: []string{"INFO " + MsgHoldStart, "INFO " + MsgRouteTarget}},
			// a2 leaves ACTIVE on its third N: nothing to hold (rule 5).
			step{at: 15, want: "a1=UNKNOWN a2=NOT_ACTIVE A=Unresolved(signal-lost) A.prev=a2 main=refuse(signal-lost) mgmt=refuse(signal-lost)",
				nologs: []string{"INFO " + MsgHoldStart}},
		)
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s, want none", got)
		}
		// The first dial, a1 to a2 at 6, and a2 to no node at 15.
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 3 {
			t.Errorf("route_target_changes_total = %v, want 3", got)
		}
	})
	t.Run("E48, E41: an inconclusive round counts without the conflict and never closes the episode", func(t *testing.T) {
		// The last conflict round is 6; a2 reads N at 9, 12 and 15.
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a2=N", want: "a2=ACTIVE* A=Resolved(a1) A.open=true"},
			step{at: 12, want: "a2=NOT_ACTIVE A.open=true"}, step{at: 15, want: "A.open=true"},
			step{at: 18, in: "a2=A", want: "a2=NOT_ACTIVE A.open=true"},
			// a2 is confirmed while a1, in its first slow round, is pending,
			// and is resolved (H40). The tick is `hold` after the last
			// conflict round and `fall` rounds without it were published,
			// but an inconclusive round does not close.
			step{at: 21, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) A.open=true main=dial(a2)",
				nologs: []string{"ERROR", "WARN", "INFO " + MsgEpisodeClosed}},
			// A return inside the episode, past its deadline: refused at
			// once, with the ERROR of the return and the WARN of the episode
			// (E43). Its held target is the node resolved last, a2.
			step{at: 24, in: "a1=A", want: "A=Unresolved(ha-conflict) A.ep=6-21:a2 main=refuse(ha-conflict)",
				logs: []string{"ERROR " + MsgConflictReturn + "|site=a", "WARN " + MsgConflictRefuse + "|site=a"}},
		)
		if n := f.countLogs("WARN " + MsgConflictRefuse); n != 1 {
			t.Errorf("%d WARN lines, want one per episode", n)
		}
	})
	t.Run("E45: a pending round inside a run is a conflict round", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a1=pending", want: "A=Held(a1,21,ha-conflict)", nologs: []string{"ERROR"}},
			// The last conflict round is 9, so the episode closes at 24 and
			// not at 21.
			step{at: 12, in: "a1=A a2=N", want: "A=Resolved(a1) A.open=true"}, step{at: 15}, step{at: 18},
			step{at: 21, want: "A.open=true"}, step{at: 24, want: "A.open=false"},
		)
	})
	t.Run("E48: the mirror of the cost of H38 is never declared while a2 fails", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"},
			// a1 is in its first slow round: pending at 6, when a2 is
			// confirmed and resolved (H40).
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// a1's answer is A; a2's SEMP fails at once from 9: rule 2 gives
			// a1 back.
			step{at: 9, in: "a1=A a2=connect", want: "a1=ACTIVE a2=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			// a2 is not the target when it leaves ACTIVE: no hold.
			step{at: 12, want: "a2=UNKNOWN A=Resolved(a1) A.open=false main=dial(a1)", nologs: []string{"INFO " + MsgHoldStart}},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
	t.Run("E48: the mirror with a2's request hanging is declared out of step", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "A=Resolved(a2) main=dial(a2)"},
			// a1, whose answer was running at 6, answers A while a2, which
			// answered A then, is pending: fresh answers. The held target is
			// a2, the node served last.
			step{at: 9, in: "a1=A a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Held(a2,24,ha-conflict) A.ep=9-24:a2 main=held(a2,24,ha-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|site=a|held=a2"}},
			// a2's request times out: it claims until its last A + 21 s (27).
			step{at: 12, in: "a2=timeout", want: "a2=UNKNOWN A=Held(a2,24,ha-conflict)"},
			step{at: 21, want: "A=Held(a2,24,ha-conflict) main=held(a2,24,ha-conflict)"},
			step{at: 24, want: "A=Unresolved(ha-conflict) main=refuse(ha-conflict)"},
			step{at: 27, want: "a1=ACTIVE a2=UNKNOWN A=Resolved(a1) main=dial(a1)"},
		)
	})
	t.Run("E48: the known case of scenarios.md 5.2 is never declared", func(t *testing.T) {
		// a1 answers fast but every other request fails at once; a2 takes
		// activity and answers out of phase, because every other request of
		// it times out (pending, A, pending, A: R10).
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 6, in: "a1=A a2=pending", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 9, in: "a1=connect a2=A", want: "a1=ACTIVE* a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// From a2's confirmation the rounds alternate between an
			// inconclusive round, in which a1 is the one fresh answerer and
			// is resolved (H40), and a round in which a1 has failed and rule
			// 2 gives Resolved(a2): the target changes every round.
			step{at: 12, in: "a1=A a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1) main=dial(a1)"},
			step{at: 15, in: "a1=connect a2=A", want: "A=Resolved(a2) main=dial(a2)"},
			step{at: 18, in: "a1=A a2=pending", want: "A=Resolved(a1) main=dial(a1)"},
			step{at: 21, in: "a1=connect a2=A", want: "A=Resolved(a2) A.open=false main=dial(a2)"},
		)
		// The first dial, a1 to a2 at 9, and one change in each round since.
		if got := f.rec.Counter(model.CounterRouteTargetChanges, "main", "r"); got != 6 {
			t.Errorf("route_target_changes_total = %v, want 6", got)
		}
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
	t.Run("E38: two pending rounds in a row across a ticker restart", func(t *testing.T) {
		// fall: 3 is set here, not the default, and the samples are those of
		// a semp.timeout of 5 s (the prober's key): a1's request of 9 runs
		// until its timeout at 14.
		f := haSteadyFall(t, 3)
		f.run(
			step{at: 3}, step{at: 6, in: "a2=A"},
			// a1's request of 9 is still running at 9, when a2 is confirmed
			// and resolved (H40) ...
			step{at: 9, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2)"},
			// ... and, after the reload restarts the ticker at its commit, at
			// 11.5, where a2 is pending in its first slow round: inconclusive
			// again with no fresh A, and Resolved(a2) stands.
			step{at: 11.5, reload: func(s *Settings) { s.Probes.Rise = 3 }, want: "A=Resolved(a2)"},
			step{at: 11.5, in: "a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)",
				nologs: []string{"ERROR", "INFO " + MsgRouteTarget}},
		)
		s, _ := f.store.Snapshot().Site("a")
		if !s.Inconclusive || len(s.InconclusiveNodes) != 2 {
			t.Errorf("mark %v %v, want inconclusive with both answers running", s.Inconclusive, s.InconclusiveNodes)
		}
		// Its failure at 14.5 leaves a2 to rule 2.
		f.run(step{at: 14.5, in: "a1=timeout a2=A", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.open=false main=dial(a2)"})
	})
	t.Run("E48: the inconclusive mark is kept across a reload", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "A=Resolved(a2)"},
			step{at: 7, reload: func(s *Settings) { s.Resolution.Hold = 20 * sec }, want: "A=Resolved(a2) A.open=false"},
			// Out of step: a1, whose answer was running at 6, answers A while
			// a2, which answered A then, is pending. The held target is a2,
			// the node resolved at 6 (H40).
			step{at: 9, in: "a1=A a2=pending", want: "A=Held(a2,29,ha-conflict) A.ep=9-29:a2",
				logs: []string{"ERROR " + MsgConflict + "|site=a|held=a2"}},
		)
	})
	t.Run("E46: a watchdog round is judged at its scheduled tick", func(t *testing.T) {
		// The last A of both nodes is at 9: their claims end at 30. No
		// result arrives after 9, so the watchdog marks each round 9 s late.
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			// Published at 21 by the clock, judged at 12: still held, no
			// WARN, while a connection of 21 is refused by the deadline.
			step{at: 12, watchdog: true, lag: 9, want: "A=Held(a1,21,ha-conflict)", decide: "main=refuse(ha-conflict)",
				nologs: []string{"WARN"}},
			step{at: 15, watchdog: true, lag: 9, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21,ha-conflict)", nologs: []string{"WARN"}},
			step{at: 18, watchdog: true, lag: 9, want: "A=Held(a1,21,ha-conflict)", nologs: []string{"WARN"}},
			// The deadline, at the tick of 21.
			step{at: 21, watchdog: true, lag: 9, want: "A=Unresolved(ha-conflict)",
				logs: []string{"WARN " + MsgConflictRefuse + "|site=a"}},
			step{at: 24, watchdog: true, lag: 9},
			// The claims, which end at 30 by the tick: published at 36 the
			// round of 27 is still a conflict round.
			step{at: 27, watchdog: true, lag: 9, want: "A=Unresolved(ha-conflict)"},
			step{at: 30, watchdog: true, lag: 9, want: "A=Unresolved(signal-lost) A.open=true"},
			step{at: 33, watchdog: true, lag: 9}, step{at: 36, watchdog: true, lag: 9},
			// The close, `hold` after the last conflict round of 27.
			step{at: 39, watchdog: true, lag: 9, want: "A.open=true"},
			step{at: 42, watchdog: true, lag: 9, want: "A.open=false",
				logs: []string{"INFO " + MsgEpisodeClosed + "|site=a"}},
		)
	})
}
