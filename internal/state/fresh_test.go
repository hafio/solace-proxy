package state

import (
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The fresh-answer rule of H38 (R13 rule 1, E48) and the episode of the
// conflict hold (R30, E41 to E46) through the store, in the sequences the
// work order names. The other sequences of the rule are in TestR13/rule1,
// TestR30ConflictHold, TestSC12, TestSC64 and TestSC66 to TestSC70.

func TestR13Rule1FreshAnswers(t *testing.T) {
	t.Run("E48: an inconclusive round keeps a Held with its deadline", func(t *testing.T) {
		// A constructed state: from round sequences the result that stands
		// is always Resolved of the node whose answer is running.
		b := activeA()
		b.Sample = samplePending()
		in := SiteInput{Nodes: two(activeA(), b), Tick: ts(6), Hold: 15 * sec, Fall: 3}
		in.Last, in.HasLast, in.Previous = model.HeldResult("a1", ts(9), model.ReasonSignalLost), true, "a1"
		out := ResolveSite(in)
		if !sameSiteResult(out.Result, model.HeldResult("a1", ts(9), model.ReasonSignalLost)) || !out.Inconclusive || out.Conflict {
			t.Errorf("outcome %+v, want Held(a1, 9, signal-lost) kept by an inconclusive round", out)
		}
	})
	t.Run("E48, E41: an inconclusive round counts without the conflict and never closes the episode", func(t *testing.T) {
		// The last conflict round is 6; a2 reads N at 9, 12 and 15.
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a2=N", want: "A=Resolved(a1) A.open=true"}, step{at: 12},
			step{at: 15, want: "a2=NOT_ACTIVE A.open=true"},
			step{at: 18, in: "a2=A", want: "a2=NOT_ACTIVE A.open=true"},
			// a2 is confirmed while a1's answer is running. The tick is
			// `hold` after the last conflict round and `fall` rounds without
			// it were published, but an inconclusive round does not close.
			step{at: 21, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1) A.open=true main=dial(a1)",
				nologs: []string{"ERROR", "WARN", "INFO " + MsgEpisodeClosed}},
			// A return inside the episode, past its deadline: refused at
			// once, with the ERROR of the return and the WARN of the episode
			// (E43).
			step{at: 24, in: "a1=A", want: "A=Unresolved(ha-conflict) A.ep=6-21:a1 main=refuse(ha-conflict)",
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
			// a1 answers in 3 to 5 s: pending at 6, when a2 is confirmed.
			step{at: 6, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1)"},
			// a1's answer is A; a2's SEMP fails at once from 9.
			step{at: 9, in: "a1=A a2=connect", want: "a1=ACTIVE a2=ACTIVE* A=Resolved(a1) main=dial(a1)"},
			step{at: 12, in: "a1=pending", want: "A=Resolved(a1)"},
			step{at: 15, in: "a1=A", want: "a2=UNKNOWN A=Resolved(a1) A.open=false main=dial(a1)"},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
	t.Run("E48: the known case of scenarios.md 5.2 is never declared", func(t *testing.T) {
		// a1 answers fast but every other request fails at once; a2 takes
		// activity with answers of 3 to 5 s, out of phase.
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=connect a2=A", want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 6, in: "a1=A a2=pending", want: "a1=ACTIVE a2=NOT_ACTIVE A=Resolved(a1)"},
			step{at: 9, in: "a1=connect a2=A", want: "a1=ACTIVE* a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			// From a2's confirmation the rounds alternate between an
			// inconclusive round, in which Resolved(a2) stands, and
			// Resolved(a2).
			step{at: 12, in: "a1=A a2=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a2) main=dial(a2)"},
			step{at: 15, in: "a1=connect a2=A", want: "A=Resolved(a2)"},
			step{at: 18, in: "a1=A a2=pending", want: "A=Resolved(a2)"},
			step{at: 21, in: "a1=connect a2=A", want: "A=Resolved(a2) A.open=false main=dial(a2)"},
		)
		if n := f.countLogs("ERROR"); n != 0 {
			t.Errorf("%d ERROR lines, want none", n)
		}
	})
	t.Run("E38: two pending rounds in a row across a ticker restart", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3}, step{at: 6, in: "a2=A"},
			// a1's request of 9 is still running at 9 and, after the reload
			// restarts the ticker at its commit, at 11.5: inconclusive again.
			step{at: 9, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1)"},
			step{at: 11.5, reload: func(s *Settings) { s.Probes.Rise = 3 }, want: "A=Resolved(a1)"},
			step{at: 11.5, want: "a1=ACTIVE a2=ACTIVE A=Resolved(a1) main=dial(a1)", nologs: []string{"ERROR"}},
			// Its failure at 14.5 resolves a2.
			step{at: 14.5, in: "a1=timeout", want: "a1=UNKNOWN a2=ACTIVE A=Resolved(a2) A.open=false main=dial(a2)"},
		)
	})
	t.Run("E48: the inconclusive mark is kept across a reload", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "A=Resolved(a1)"},
			step{at: 7, reload: func(s *Settings) { s.Resolution.Hold = 20 * sec }, want: "A=Resolved(a1) A.open=false"},
			// Out of step: a1, whose answer was running at 6, answers A while
			// a2, which answered A then, is pending.
			step{at: 9, in: "a1=A a2=pending", want: "A=Held(a1,29,ha-conflict) A.ep=9-29:a1",
				logs: []string{"ERROR " + MsgConflict + "|site=a|held=a1"}},
		)
	})
	t.Run("E46: a watchdog round is judged at its scheduled tick", func(t *testing.T) {
		// The last A of both nodes is at 9: their claims end at 33. No
		// result arrives after 9, so the watchdog marks each round 9 s late.
		f := conflictSC12(t)
		f.run(
			step{at: 9},
			// Published at 21 by the clock, judged at 12: still held, no
			// WARN, while a connection of 21 is refused by the deadline.
			step{at: 12, watchdog: true, lag: 9, want: "A=Held(a1,21,ha-conflict)", decide: "main=refuse(ha-conflict)",
				nologs: []string{"WARN"}},
			step{at: 15, watchdog: true, lag: 9, want: "A=Held(a1,21,ha-conflict)", nologs: []string{"WARN"}},
			step{at: 18, watchdog: true, lag: 9, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a1,21,ha-conflict)", nologs: []string{"WARN"}},
			// The deadline, at the tick of 21.
			step{at: 21, watchdog: true, lag: 9, want: "A=Unresolved(ha-conflict)",
				logs: []string{"WARN " + MsgConflictRefuse + "|site=a"}},
			step{at: 24, watchdog: true, lag: 9}, step{at: 27, watchdog: true, lag: 9},
			// The claims, which end at 33 by the tick: published at 39 the
			// round of 30 is still a conflict round.
			step{at: 30, watchdog: true, lag: 9, want: "A=Unresolved(ha-conflict)"},
			step{at: 33, watchdog: true, lag: 9, want: "A=Unresolved(signal-lost) A.open=true"},
			step{at: 36, watchdog: true, lag: 9}, step{at: 39, watchdog: true, lag: 9},
			// The close, `hold` after the last conflict round of 30.
			step{at: 42, watchdog: true, lag: 9, want: "A.open=true"},
			step{at: 45, watchdog: true, lag: 9, want: "A.open=false",
				logs: []string{"INFO " + MsgEpisodeClosed + "|site=a"}},
		)
	})
}
