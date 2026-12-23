package state

import (
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// The rules of docs/plan/scenarios.md section 3 on the pure functions, one
// test per rule and one subtest per row.

// ts is second s on the scale of the unit tests.
func ts(s int) time.Time { return testkit.DefaultStart().Add(time.Duration(s) * sec) }

func sampleA() model.NodeSample { return model.NodeSample{Sample: model.SampleA} }
func sampleN() model.NodeSample { return model.NodeSample{Sample: model.SampleN} }
func sampleX() model.NodeSample { return model.NodeSample{Sample: model.SampleX} }
func samplePending() model.NodeSample {
	return model.NodeSample{Sample: model.SampleU, Detail: model.ResultPending}
}
func sampleTimeout() model.NodeSample {
	return model.NodeSample{Sample: model.SampleU, Detail: model.ResultTimeout}
}

func TestR8Sample(t *testing.T) {
	ok := func(role, primary, backup string) model.P1Outcome {
		return model.P1Outcome{Result: model.ResultOK, Role: role, PrimaryActivity: primary, BackupActivity: backup}
	}
	for name, tc := range map[string]struct {
		p1   model.P1Outcome
		want model.Sample
	}{
		"primary local active":       {ok("Primary", "Local Active", "Shutdown"), model.SampleA},
		"backup local active":        {ok("Backup", "Shutdown", "Local Active"), model.SampleA},
		"primary reads its own row":  {ok("Primary", "Mate Active", "Local Active"), model.SampleN},
		"backup reads its own row":   {ok("Backup", "Local Active", "Mate Active"), model.SampleN},
		"any other activity is N":    {ok("Primary", "Subscriptions Pending", ""), model.SampleN},
		"empty activity is N":        {ok("Backup", "", ""), model.SampleN},
		"case matters":               {ok("Primary", "local active", ""), model.SampleN},
		"whitespace is trimmed, E26": {ok(" Primary ", " Local Active\n", ""), model.SampleA},
		"monitor role is X":          {ok("Monitor", "Local Active", "Local Active"), model.SampleX},
		"empty role is X":            {ok("", "Local Active", ""), model.SampleX},
	} {
		t.Run(name, func(t *testing.T) {
			got := SampleOf(tc.p1)
			if got.Sample != tc.want || got.Detail != "" {
				t.Errorf("SampleOf = %+v, want %s", got, tc.want)
			}
			if !IsAnswer(got) || IsPending(got) {
				t.Errorf("an answer must count as one: %+v", got)
			}
		})
	}
	for _, r := range model.AllProbeResults() {
		if r == model.ResultOK {
			continue
		}
		t.Run("U "+string(r), func(t *testing.T) {
			got := SampleOf(model.P1Outcome{Result: r, Role: "Primary", PrimaryActivity: "Local Active"})
			if got.Sample != model.SampleU || got.Detail != r {
				t.Errorf("SampleOf = %+v, want U with detail %s", got, r)
			}
			if IsAnswer(got) || IsPending(got) != (r == model.ResultPending) {
				t.Errorf("IsAnswer/IsPending wrong for %+v", got)
			}
		})
	}
	if s := FailedSample(); s.Sample != model.SampleU || IsPending(s) || IsAnswer(s) {
		t.Errorf("FailedSample = %+v, want a failed U", s)
	}
}

func TestR10Debounce(t *testing.T) {
	active := Debounce{Verdict: model.VerdictActive}
	notActive := Debounce{Verdict: model.VerdictNotActive}
	for name, tc := range map[string]struct {
		start   Debounce
		samples []model.NodeSample
		want    []model.Verdict
	}{
		"two A confirm": {NewDebounce(), []model.NodeSample{sampleA(), sampleA()},
			[]model.Verdict{model.VerdictUnknown, model.VerdictActive}},
		"the count is kept through pending": {NewDebounce(), []model.NodeSample{sampleA(), samplePending(), sampleA()},
			[]model.Verdict{model.VerdictUnknown, model.VerdictUnknown, model.VerdictActive}},
		"a failure resets the count": {NewDebounce(), []model.NodeSample{sampleA(), sampleTimeout(), sampleA(), sampleA()},
			[]model.Verdict{model.VerdictUnknown, model.VerdictUnknown, model.VerdictUnknown, model.VerdictActive}},
		"N is NOT_ACTIVE at once": {NewDebounce(), []model.NodeSample{sampleN()}, []model.Verdict{model.VerdictNotActive}},
		"N resets the count": {NewDebounce(), []model.NodeSample{sampleA(), sampleN(), sampleA()},
			[]model.Verdict{model.VerdictUnknown, model.VerdictNotActive, model.VerdictNotActive}},
		"ACTIVE falls after two N": {active, []model.NodeSample{sampleN(), sampleN()},
			[]model.Verdict{model.VerdictActive, model.VerdictNotActive}},
		"ACTIVE falls to UNKNOWN after two U": {active, []model.NodeSample{sampleTimeout(), sampleTimeout()},
			[]model.Verdict{model.VerdictActive, model.VerdictUnknown}},
		"pending counts in the fall run": {active, []model.NodeSample{samplePending(), sampleTimeout()},
			[]model.Verdict{model.VerdictActive, model.VerdictUnknown}},
		"a fall run with an N ends NOT_ACTIVE": {active, []model.NodeSample{sampleN(), sampleTimeout()},
			[]model.Verdict{model.VerdictActive, model.VerdictNotActive}},
		"a fall run that ends on an N ends NOT_ACTIVE": {active, []model.NodeSample{samplePending(), sampleN()},
			[]model.Verdict{model.VerdictActive, model.VerdictNotActive}},
		"an A resets the fall run": {active, []model.NodeSample{sampleN(), sampleA(), sampleTimeout(), sampleA(), sampleN()},
			[]model.Verdict{model.VerdictActive, model.VerdictActive, model.VerdictActive, model.VerdictActive, model.VerdictActive}},
		"NOT_ACTIVE turns UNKNOWN after two U": {notActive, []model.NodeSample{samplePending(), sampleTimeout()},
			[]model.Verdict{model.VerdictNotActive, model.VerdictUnknown}},
		"NOT_ACTIVE rises on two A": {notActive, []model.NodeSample{sampleA(), sampleA()},
			[]model.Verdict{model.VerdictNotActive, model.VerdictActive}},
	} {
		t.Run(name, func(t *testing.T) {
			d := tc.start
			for i, s := range tc.samples {
				d = d.Next(s, 2, 2)
				if d.Verdict != tc.want[i] {
					t.Errorf("sample %d (%+v): verdict %s, want %s", i, s, d.Verdict, tc.want[i])
				}
			}
		})
	}
	t.Run("a fresh UNKNOWN keeps no count", func(t *testing.T) {
		d := Debounce{Verdict: model.VerdictActive, Rise: 2}
		for range 2 {
			d = d.Next(sampleTimeout(), 2, 2)
		}
		if d != NewDebounce() {
			t.Errorf("after the fall: %+v, want a fresh UNKNOWN", d)
		}
	})
	t.Run("rise 1 confirms at the first A", func(t *testing.T) {
		if d := NewDebounce().Next(sampleA(), 1, 2); d.Verdict != model.VerdictActive {
			t.Errorf("verdict %s, want ACTIVE", d.Verdict)
		}
	})
	t.Run("fall 1 leaves at the first N or U", func(t *testing.T) {
		if d := active.Next(sampleN(), 2, 1); d.Verdict != model.VerdictNotActive {
			t.Errorf("verdict %s, want NOT_ACTIVE", d.Verdict)
		}
		if d := active.Next(sampleTimeout(), 2, 1); d.Verdict != model.VerdictUnknown {
			t.Errorf("verdict %s, want UNKNOWN", d.Verdict)
		}
	})
}

func TestR11RoleGuard(t *testing.T) {
	t.Run("X excludes at once from any verdict", func(t *testing.T) {
		for _, v := range model.AllVerdicts() {
			if d := (Debounce{Verdict: v, Rise: 1, FallRun: 2}).Next(sampleX(), 2, 2); d != (Debounce{Verdict: model.VerdictExcluded}) {
				t.Errorf("from %s: %+v, want EXCLUDED", v, d)
			}
		}
	})
	t.Run("failures and pending keep EXCLUDED", func(t *testing.T) {
		d := Debounce{Verdict: model.VerdictExcluded}
		for _, s := range []model.NodeSample{sampleTimeout(), samplePending(), sampleTimeout(), sampleTimeout()} {
			if d = d.Next(s, 2, 2); d.Verdict != model.VerdictExcluded {
				t.Fatalf("after %+v: %s, want EXCLUDED", s, d.Verdict)
			}
		}
	})
	t.Run("an answer with a messaging role leaves EXCLUDED", func(t *testing.T) {
		d := Debounce{Verdict: model.VerdictExcluded}
		if got := d.Next(sampleN(), 2, 2); got.Verdict != model.VerdictNotActive {
			t.Errorf("N: %s, want NOT_ACTIVE", got.Verdict)
		}
		got := d.Next(sampleA(), 2, 2)
		if got.Verdict != model.VerdictUnknown || got.Rise != 1 {
			t.Errorf("first A: %+v, want UNKNOWN with one A", got)
		}
		if got = got.Next(sampleA(), 2, 2); got.Verdict != model.VerdictActive {
			t.Errorf("second A: %s, want ACTIVE", got.Verdict)
		}
	})
	t.Run("one ERROR with the role quoted", func(t *testing.T) {
		set := haSettings()
		f := newFixture(t, set)
		f.run(step{at: 0, in: "a1=A a2=X", logs: []string{"ERROR " + MsgExcluded + "|node=a2|role=Monitor"}},
			step{at: 3}, step{at: 6}, step{at: 9, want: "a2=EXCLUDED A=Resolved(a1) A.sb=- mgmt=refuse(standby-unavailable)"})
		if n := f.countLogs("ERROR " + MsgExcluded); n != 1 {
			t.Errorf("%d ERROR lines, want 1", n)
		}
	})
}

func TestR12OneNodeSite(t *testing.T) {
	one := func(v model.Verdict, latestA bool) SiteInput {
		return SiteInput{
			Nodes: []NodeFacts{{Name: "a1", Verdict: v, LatestA: latestA, Sample: sampleA(), Claims: true}},
			Tick:  ts(0), Hold: 15 * sec, Fall: 2, InRun: true,
		}
	}
	t.Run("no conflict and no standby", func(t *testing.T) {
		out := ResolveSite(one(model.VerdictActive, true))
		if !sameSiteResult(out.Result, model.ResolvedResult("a1")) || out.Conflict || out.Standby != "" || out.Rule != 2 {
			t.Errorf("outcome %+v, want Resolved(a1) by rule 2", out)
		}
	})
	t.Run("not active", func(t *testing.T) {
		out := ResolveSite(one(model.VerdictNotActive, false))
		if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonNoneActive)) {
			t.Errorf("result %+v, want Unresolved(none-active)", out.Result)
		}
	})
	t.Run("store", func(t *testing.T) {
		// One node per site: active/active resolves and the standby node
		// slots refuse (R23 row 6).
		f := dr11(t)
		f.run(step{at: 3, want: "A=Resolved(a1) A.sb=- B=Resolved(b1) B.sb=- sitea=dial(a1) sitea.sb=refuse(standby-unavailable) " +
			"orders=dial(a1) orders.sa=dial(b1) orders.as=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"})
		// 2 + 1 nodes: the two-node site by its election, the one-node site
		// from its node alone; of the standby node slots only the one on
		// the two-node site resolves.
		g := dr21(t)
		g.run(step{at: 3, want: "A=Resolved(a1) A.sb=a2 B=Resolved(b1) B.sb=- " +
			"orders.as=dial(a2) orders.ss=refuse(standby-unavailable) audit.as=refuse(standby-unavailable) audit.ss=dial(a2)"})
	})
}

// two builds the facts of a two-node site.
func two(a, b NodeFacts) []NodeFacts {
	a.Name, b.Name = "a1", "a2"
	return []NodeFacts{a, b}
}

func activeA() NodeFacts {
	return NodeFacts{Verdict: model.VerdictActive, LatestA: true, Sample: sampleA(), Claims: true}
}

func TestR13(t *testing.T) {
	base := func(nodes []NodeFacts) SiteInput {
		return SiteInput{Nodes: nodes, Tick: ts(6), Hold: 15 * sec, Fall: 2}
	}
	t.Run("rule1", func(t *testing.T) {
		t.Run("conflict on fresh answers, a target to hold", func(t *testing.T) {
			in := base(two(activeA(), activeA()))
			in.Last, in.HasLast, in.Previous, in.Settled = model.ResolvedResult("a1"), true, "a1", true
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.HeldResult("a1", ts(21), model.ReasonHAConflict)) {
				t.Errorf("result %+v, want Held(a1, 21, ha-conflict)", out.Result)
			}
			if out.Rule != 1 || !out.Conflict || !out.Opened || out.Returned || !out.InRun || out.Standby != "" ||
				out.Episode.HeldNode != "a1" || !out.Episode.Open || !out.Episode.Deadline.Equal(ts(21)) || out.Previous != "a1" {
				t.Errorf("outcome %+v", out)
			}
			// The hold keeps the mark, and it was not what was missing.
			if !out.Settled || out.NotSettled {
				t.Errorf("mark %v, not settled %v; want the mark kept", out.Settled, out.NotSettled)
			}
		})
		t.Run("the pair was not seen settled: nothing held, H41", func(t *testing.T) {
			// The same round without the mark: a1 was served, but no round of
			// the run saw a2 answer N beside it (R30 point 2, E64).
			in := base(two(activeA(), activeA()))
			in.Last, in.HasLast, in.Previous = model.ResolvedResult("a1"), true, "a1"
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || !out.Conflict || !out.Opened ||
				out.Episode.HeldNode != "" || !out.Episode.Deadline.Equal(ts(21)) || out.Previous != "" {
				t.Errorf("outcome %+v, want Unresolved(ha-conflict) with nothing held", out)
			}
			if !out.NotSettled || out.Settled {
				t.Errorf("not settled %v, mark %v; want the missing mark reported and no mark left", out.NotSettled, out.Settled)
			}
		})
		t.Run("nothing published before: nothing held", func(t *testing.T) {
			out := ResolveSite(base(two(activeA(), activeA())))
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || !out.Opened || out.Episode.HeldNode != "" {
				t.Errorf("outcome %+v, want Unresolved(ha-conflict) with nothing held", out)
			}
			// Nothing was served: the mark is not what is missing.
			if out.NotSettled {
				t.Errorf("outcome %+v, want no missing mark reported", out)
			}
		})
		t.Run("the last result was a refusal: nothing held", func(t *testing.T) {
			in := base(two(activeA(), activeA()))
			in.Last, in.HasLast, in.Settled = model.UnresolvedResult(model.ReasonSignalLost), true, true
			if out := ResolveSite(in); out.Episode.HeldNode != "" || out.Result.Kind != model.SiteUnresolved || out.NotSettled {
				t.Errorf("outcome %+v, want nothing held", out)
			}
		})
		t.Run("H40: a fresh A beside a running answer resolves the fresh answerer", func(t *testing.T) {
			// Both orders: the answer of the target a1 is running (the round
			// at 6 of SC71), or that of the other node. From round sequences
			// it is always the target's (TestR13Rule1FreshAnswers).
			for _, tc := range []struct{ running, fresh model.NodeName }{{"a1", "a2"}, {"a2", "a1"}} {
				a, b := activeA(), activeA()
				if tc.running == "a1" {
					a.Sample = samplePending()
				} else {
					b.Sample = samplePending()
				}
				in := base(two(a, b))
				in.Last, in.HasLast, in.Previous = model.ResolvedResult("a1"), true, "a1"
				in.Episode.Episode = model.Episode{Open: true, Opened: ts(-30), Deadline: ts(-15), LastConflict: ts(-30), RoundsSince: 9}
				out := ResolveSite(in)
				// The previous target and the standby node follow the result:
				// the other node is ACTIVE, so there is no standby node.
				if !sameSiteResult(out.Result, model.ResolvedResult(tc.fresh)) || out.Previous != tc.fresh || out.Standby != "" || out.Rule != 1 {
					t.Errorf("running %s: outcome %+v, want Resolved(%s) by rule 1", tc.running, out, tc.fresh)
				}
				// Everything else is as in any inconclusive round: the mark
				// with the node whose answer is running, no conflict round.
				if out.Conflict || out.Opened || out.Returned || out.InRun || !out.Inconclusive ||
					len(out.Running) != 1 || out.Running[0] != tc.running {
					t.Errorf("running %s: outcome %+v, want an inconclusive mark and no conflict", tc.running, out)
				}
				// It counts as a round without the conflict, never closes and
				// re-times nothing.
				if out.Closed || !out.Episode.Open || out.Episode.RoundsSince != 10 ||
					!out.Episode.Deadline.Equal(ts(-15)) || !out.Episode.LastConflict.Equal(ts(-30)) {
					t.Errorf("running %s: episode %+v, want open with 10 rounds since", tc.running, out.Episode)
				}
			}
		})
		t.Run("both answers running: inconclusive, the last result stands", func(t *testing.T) {
			a, b := activeA(), activeA()
			a.Sample, b.Sample = samplePending(), samplePending()
			in := base(two(a, b))
			in.Last, in.HasLast, in.Previous = model.ResolvedResult("a2"), true, "a2"
			in.Episode.Episode = model.Episode{Open: true, Opened: ts(-30), Deadline: ts(-15), LastConflict: ts(-30), RoundsSince: 9}
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.ResolvedResult("a2")) || out.Previous != "a2" || out.Conflict || !out.Inconclusive ||
				len(out.Running) != 2 || out.InRun || out.Rule != 1 {
				t.Errorf("outcome %+v, want the last result and an inconclusive mark", out)
			}
			// It counts as a round without the conflict and never closes.
			if out.Closed || !out.Episode.Open || out.Episode.RoundsSince != 10 {
				t.Errorf("episode %+v, want open with 10 rounds since", out.Episode)
			}
		})
		t.Run("inconclusive before any publication", func(t *testing.T) {
			a, b := activeA(), activeA()
			b.Sample = samplePending()
			// H40 needs no result published before.
			if out := ResolveSite(base(two(a, b))); !sameSiteResult(out.Result, model.ResolvedResult("a1")) || !out.Inconclusive {
				t.Errorf("outcome %+v, want Resolved(a1), inconclusive", out)
			}
			a.Sample = samplePending()
			if out := ResolveSite(base(two(a, b))); !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonSignalLost)) {
				t.Errorf("result %+v, want Unresolved(signal-lost)", out.Result)
			}
		})
		t.Run("a stale answer is not fresh", func(t *testing.T) {
			b := activeA()
			b.Sample = sampleTimeout() // cannot be: a failure takes the latest A away; guards the test
			b.LatestA = true
			in := base(two(activeA(), b))
			in.Last, in.HasLast = model.ResolvedResult("a2"), true
			out := ResolveSite(in)
			if out.Conflict || !out.Inconclusive {
				t.Errorf("outcome %+v, want inconclusive", out)
			}
			// H40 needs the other answer to be running: a1's A does not win
			// here and the last result stands.
			if !sameSiteResult(out.Result, model.ResolvedResult("a2")) {
				t.Errorf("result %+v, want the last result Resolved(a2)", out.Result)
			}
		})
		t.Run("inside a run without two claims: the last result stands", func(t *testing.T) {
			// A reload has just lowered a2's claim end, so the round is no
			// conflict round; H40 applies outside a run only.
			b := activeA()
			b.Sample, b.Claims = samplePending(), false
			in := base(two(activeA(), b))
			in.InRun = true
			in.Last, in.HasLast, in.Previous = model.HeldResult("a2", ts(18), model.ReasonHAConflict), true, "a2"
			in.Episode = model.SiteEpisode{Episode: model.Episode{Open: true, Opened: ts(3), Deadline: ts(18), LastConflict: ts(3)}, HeldNode: "a2"}
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.HeldResult("a2", ts(18), model.ReasonHAConflict)) || out.Conflict || !out.Inconclusive || out.InRun {
				t.Errorf("outcome %+v, want the last result Held(a2, 18, ha-conflict), inconclusive", out)
			}
		})
		t.Run("out of step after an inconclusive round", func(t *testing.T) {
			for _, running := range []model.NodeName{"a1", "a2"} {
				// The round before resolved the node that answered A then
				// (H40): it is the held target (R30 point 2).
				a, b := activeA(), activeA()
				fresh := model.NodeName("a1")
				if running == "a1" {
					b.Sample = samplePending()
					fresh = "a2"
				} else {
					a.Sample = samplePending()
				}
				in := base(two(a, b))
				in.WasInconclusive, in.Running = true, []model.NodeName{running}
				in.Last, in.HasLast, in.Previous, in.Settled = model.ResolvedResult(fresh), true, fresh, true
				out := ResolveSite(in)
				if !out.Conflict || !out.Opened || out.Inconclusive || out.Running != nil {
					t.Errorf("running %s: outcome %+v, want a conflict", running, out)
				}
				if !sameSiteResult(out.Result, model.HeldResult(fresh, ts(21), model.ReasonHAConflict)) || out.Episode.HeldNode != fresh {
					t.Errorf("running %s: outcome %+v, want Held(%s, 21, ha-conflict)", running, out, fresh)
				}
			}
		})
		t.Run("the node that answered then is not pending now: no fresh pair", func(t *testing.T) {
			a, b := activeA(), activeA()
			a.Sample = samplePending()
			b.Sample = samplePending()
			in := base(two(a, b))
			in.WasInconclusive, in.Running = true, []model.NodeName{"a2"}
			if out := ResolveSite(in); out.Conflict {
				t.Errorf("outcome %+v, want inconclusive", out)
			}
		})
		t.Run("kept claims in an unbroken run", func(t *testing.T) {
			unknown := NodeFacts{Verdict: model.VerdictUnknown, Sample: sampleTimeout(), Claims: true}
			in := base(two(unknown, unknown))
			in.InRun = true
			in.Episode = model.SiteEpisode{Episode: model.Episode{Open: true, Opened: ts(-15), Deadline: ts(0), LastConflict: ts(3)}, HeldNode: "a1"}
			in.Previous = "a1"
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || !out.Conflict || out.Opened || out.Returned {
				t.Errorf("outcome %+v, want the run to go on, refused", out)
			}
			// Unresolved(ha-conflict) clears the previous target (R30 point 5).
			if out.Previous != "" || !out.Episode.LastConflict.Equal(ts(6)) {
				t.Errorf("previous %q, last conflict %s", out.Previous, out.Episode.LastConflict)
			}
			in.InRun = false
			if out := ResolveSite(in); out.Conflict {
				t.Errorf("outside a run a kept claim does not count: %+v", out)
			}
		})
		t.Run("a claim and a fresh pair in a run", func(t *testing.T) {
			b := activeA()
			b.Sample = samplePending()
			in := base(two(activeA(), b))
			in.InRun = true
			in.Episode.Episode = model.Episode{Open: true, Opened: ts(3), Deadline: ts(18), LastConflict: ts(3)}
			if out := ResolveSite(in); !out.Conflict || out.Opened || out.Returned {
				t.Errorf("outcome %+v, want a conflict round inside the run", out)
			}
		})
		t.Run("a conflict that returns holds the result published last", func(t *testing.T) {
			in := base(two(activeA(), activeA()))
			in.Last, in.HasLast, in.Settled = model.ResolvedResult("a2"), true, true
			in.Episode = model.SiteEpisode{Episode: model.Episode{Open: true, Opened: ts(-3), Deadline: ts(12), LastConflict: ts(0), RoundsSince: 1}, HeldNode: "a1"}
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.HeldResult("a2", ts(12), model.ReasonHAConflict)) || !out.Returned || out.Opened {
				t.Errorf("outcome %+v, want Held(a2, 12, ha-conflict), returned", out)
			}
			// A return needs the mark as an opening does (E64): without it
			// the episode keeps no held target and the round is refused.
			in.Settled = false
			out = ResolveSite(in)
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || !out.Returned || !out.NotSettled || out.Episode.HeldNode != "" {
				t.Errorf("outcome %+v, want Unresolved(ha-conflict), returned with nothing held", out)
			}
		})
		t.Run("a conflict round without the mark is never a dial, E64", func(t *testing.T) {
			// A constructed state: a round sequence cannot reach it, since a
			// held target is set only with the mark and a Held result keeps
			// it. Inside a run, with a held target and the deadline ahead,
			// the hold still needs the mark.
			in := base(two(activeA(), activeA()))
			in.InRun = true
			in.Last, in.HasLast, in.Previous = model.HeldResult("a1", ts(18), model.ReasonHAConflict), true, "a1"
			in.Episode = model.SiteEpisode{Episode: model.Episode{Open: true, Opened: ts(3), Deadline: ts(18), LastConflict: ts(3)}, HeldNode: "a1"}
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || !out.Conflict || out.Opened || out.Returned || out.Settled {
				t.Errorf("outcome %+v, want Unresolved(ha-conflict) inside the run", out)
			}
			in.Settled = true
			if out := ResolveSite(in); !sameSiteResult(out.Result, model.HeldResult("a1", ts(18), model.ReasonHAConflict)) || !out.Settled {
				t.Errorf("outcome %+v, want Held(a1, 18, ha-conflict) with the mark", out)
			}
		})
		t.Run("E35: a stale Held that stands is published as Unresolved", func(t *testing.T) {
			// Both answers are running, so the last result stands (with one
			// fresh A the round resolves that node, H40).
			a, b := activeA(), activeA()
			a.Sample, b.Sample = samplePending(), samplePending()
			in := base(two(a, b))
			in.Last, in.HasLast = model.HeldResult("a1", ts(6), model.ReasonSignalLost), true
			if out := ResolveSite(in); !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonSignalLost)) {
				t.Errorf("result %+v, want Unresolved(signal-lost)", out.Result)
			}
		})
		t.Run("a re-evaluation refuses and is not a round", func(t *testing.T) {
			in := base(two(activeA(), activeA()))
			in.Reeval = true
			in.Last, in.HasLast = model.ResolvedResult("a1"), true
			in.Episode = model.SiteEpisode{Episode: model.Episode{Open: true, Opened: ts(0), Deadline: ts(15), LastConflict: ts(3)}, HeldNode: "a1"}
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonHAConflict)) || out.Opened || out.Returned ||
				out.InRun || out.Episode.HeldNode != "" || !out.Episode.LastConflict.Equal(ts(3)) {
				t.Errorf("outcome %+v", out)
			}
			b := activeA()
			b.Sample = model.NodeSample{}
			in = base(two(b, b))
			in.Reeval = true
			in.Last, in.HasLast = model.ResolvedResult("a1"), true
			in.Episode.Episode = model.Episode{Open: true, RoundsSince: 2}
			out = ResolveSite(in)
			if !sameSiteResult(out.Result, model.ResolvedResult("a1")) || out.Inconclusive || out.Episode.RoundsSince != 2 {
				t.Errorf("inconclusive re-evaluation: %+v", out)
			}
		})
	})
	t.Run("rule2", func(t *testing.T) {
		suspect := NodeFacts{Verdict: model.VerdictActive, Sample: sampleN()}
		for name, nodes := range map[string][]NodeFacts{
			"the other NOT_ACTIVE":      two(NodeFacts{Verdict: model.VerdictNotActive, Sample: sampleN()}, activeA()),
			"the other a suspect, O5 6": two(suspect, activeA()),
			"the other UNKNOWN":         two(NodeFacts{Verdict: model.VerdictUnknown}, activeA()),
		} {
			in := base(nodes)
			in.Previous = "a1"
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, model.ResolvedResult("a2")) || out.Rule != 2 || out.Previous != "a2" {
				t.Errorf("%s: outcome %+v, want Resolved(a2) by rule 2", name, out)
			}
		}
	})
	t.Run("rule3", func(t *testing.T) {
		suspect := NodeFacts{Verdict: model.VerdictActive, Sample: sampleTimeout()}
		notActive := NodeFacts{Verdict: model.VerdictNotActive, Sample: sampleN()}
		// The fall tolerance: a lone suspect that is the previous target.
		in := base(two(suspect, notActive))
		in.Previous = "a1"
		out := ResolveSite(in)
		if !sameSiteResult(out.Result, model.ResolvedResult("a1")) || out.Rule != 3 || out.Standby != "a2" {
			t.Errorf("outcome %+v, want Resolved(a1) by rule 3 with a2 standby", out)
		}
		// A lone suspect that is not the previous target is passed over and
		// rule 5 decides (E62): the silent previous target is held while its
		// hold runs, and the suspect, being ACTIVE, keeps the site from
		// none-active.
		silent := NodeFacts{Verdict: model.VerdictUnknown, Sample: sampleTimeout(), HoldStart: ts(0)}
		for _, tc := range []struct {
			name     string
			nodes    []NodeFacts
			previous model.NodeName
			hold     time.Duration
			want     model.SiteResult
		}{
			{"no previous target", two(suspect, notActive), "", 15 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
			{"the previous target is NOT_ACTIVE", two(suspect, notActive), "a2", 15 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
			{"the hold of the silent previous target runs", two(suspect, silent), "a2", 15 * sec, model.HeldResult("a2", ts(15), model.ReasonSignalLost)},
			{"the hold of the silent previous target is over", two(suspect, silent), "a2", 6 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
		} {
			in := base(tc.nodes)
			in.Previous, in.Hold = tc.previous, tc.hold
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, tc.want) || out.Rule != 5 || out.Previous != tc.previous || out.Standby != "" {
				t.Errorf("%s: outcome %+v, want %+v by rule 5", tc.name, out, tc.want)
			}
		}
	})
	t.Run("rule4", func(t *testing.T) {
		suspect := NodeFacts{Verdict: model.VerdictActive, Sample: sampleTimeout()}
		in := base(two(suspect, suspect))
		in.Previous = "a2"
		if out := ResolveSite(in); !sameSiteResult(out.Result, model.ResolvedResult("a2")) || out.Rule != 4 {
			t.Errorf("outcome %+v, want the previous target by rule 4", out)
		}
		in.Previous = ""
		if out := ResolveSite(in); !sameSiteResult(out.Result, model.UnresolvedResult(model.ReasonSignalLost)) || out.Rule != 4 {
			t.Errorf("outcome %+v, want Unresolved(signal-lost) by rule 4", out)
		}
		// Through the store, at the defaults: both nodes of a conflict read N
		// in one round. The run ends and the previous target is kept for
		// that round.
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a1=N a2=N", want: "a1=ACTIVE* a2=ACTIVE* A=Resolved(a1) A.prev=a1 main=dial(a1)"},
			step{at: 12, want: "a1=NOT_ACTIVE a2=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
		)
	})
	t.Run("rule5", func(t *testing.T) {
		unknown := NodeFacts{Verdict: model.VerdictUnknown, Sample: sampleTimeout()}
		notActive := NodeFacts{Verdict: model.VerdictNotActive, Sample: sampleN()}
		excluded := NodeFacts{Verdict: model.VerdictExcluded, Sample: sampleX()}
		held := unknown
		held.HoldStart = ts(0)
		for name, tc := range map[string]struct {
			nodes    []NodeFacts
			previous model.NodeName
			hold     time.Duration
			want     model.SiteResult
		}{
			"the hold of the previous target runs": {two(held, notActive), "a1", 15 * sec, model.HeldResult("a1", ts(15), model.ReasonSignalLost)},
			"the hold is over":                     {two(held, notActive), "a1", 6 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
			"hold 0 never holds":                   {two(held, notActive), "a1", 0, model.UnresolvedResult(model.ReasonSignalLost)},
			"UNKNOWN but not the previous target":  {two(held, notActive), "a2", 15 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
			"no previous target":                   {two(unknown, unknown), "", 15 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
			"every node NOT_ACTIVE":                {two(notActive, notActive), "a1", 15 * sec, model.UnresolvedResult(model.ReasonNoneActive)},
			"NOT_ACTIVE and EXCLUDED":              {two(notActive, excluded), "a1", 15 * sec, model.UnresolvedResult(model.ReasonNoneActive)},
			"one UNKNOWN, one NOT_ACTIVE":          {two(notActive, unknown), "a1", 15 * sec, model.UnresolvedResult(model.ReasonSignalLost)},
		} {
			in := base(tc.nodes)
			in.Previous, in.Hold = tc.previous, tc.hold
			out := ResolveSite(in)
			if !sameSiteResult(out.Result, tc.want) || out.Rule != 5 {
				t.Errorf("%s: outcome %+v, want %+v by rule 5", name, out, tc.want)
			}
			if out.Previous != tc.previous {
				t.Errorf("%s: the previous target changed to %q", name, out.Previous)
			}
		}
	})
}

func TestR14Hold(t *testing.T) {
	t.Run("HoldRuns", func(t *testing.T) {
		if !HoldRuns(ts(6), 15*sec, ts(20)) || HoldRuns(ts(6), 15*sec, ts(21)) || HoldRuns(time.Time{}, 15*sec, ts(0)) || HoldRuns(ts(6), 0, ts(6)) {
			t.Errorf("HoldRuns: wrong edge")
		}
	})
	t.Run("the hold counts from the tick of the verdict, not from publication", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect", lag: 2},
			step{at: 6, lag: 2, want: "A=Held(a1,21) main=held(a1,21)", logs: []string{"INFO " + MsgHoldStart + "|node=a1|cause=signal-lost"}})
		s, _ := f.store.Snapshot().Site("a")
		if !s.HoldStart.Equal(f.at(6)) || s.Previous != "a1" {
			t.Errorf("hold start %s, previous %q; want 6, a1", f.secs(s.HoldStart), s.Previous)
		}
		if got := f.gauge(model.GaugeSiteHoldUntil, "a"); got != float64(f.at(21).Unix()) {
			t.Errorf("site_hold_until = %v, want the Unix time of 21", got)
		}
		f.run(step{at: 21, want: "A=Unresolved(signal-lost)", logs: []string{"INFO " + MsgHoldEnd}})
		if got := f.gauge(model.GaugeSiteHoldUntil, "a"); got != 0 {
			t.Errorf("site_hold_until = %v, want 0", got)
		}
	})
	t.Run("hold 0: refused at once", func(t *testing.T) {
		set := haSettings()
		set.Resolution.Hold = 0
		f := newFixture(t, set)
		f.steady("a1=A a2=N")
		f.run(step{at: 3, in: "a1=connect", want: "main=dial(a1)"},
			step{at: 6, want: "a1=UNKNOWN A=Unresolved(signal-lost) main=refuse(signal-lost)"})
		if n := f.countLogs("INFO " + MsgHoldStart); n != 0 {
			t.Errorf("a hold started with hold 0")
		}
	})
	t.Run("the hold ends when the target answers N", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21)"},
			step{at: 9, in: "a1=N", want: "a1=NOT_ACTIVE A=Unresolved(none-active) main=refuse(none-active)"},
			// A later failure does not bring it back.
			step{at: 12, in: "a1=connect"}, step{at: 15, want: "a1=UNKNOWN A=Unresolved(signal-lost)"})
	})
	t.Run("the hold is not restarted by a second fall to UNKNOWN", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21)"},
			// One A, then silence again: the node never left UNKNOWN.
			step{at: 9, in: "a1=A"}, step{at: 12, in: "a1=connect", want: "A=Held(a1,21)"},
			step{at: 21, want: "A=Unresolved(signal-lost)"})
	})
	t.Run("a suspect does not end the hold of a silent target", func(t *testing.T) {
		// The held a1 of a conflict goes silent after its A at 6 and a2 reads
		// N from 12: a2 is then a suspect that was never the target.
		f := conflictSC12(t)
		f.run(
			step{at: 9, in: "a1=pending", want: "a1=ACTIVE a2=ACTIVE A=Held(a1,21,ha-conflict)"},
			// a1 leaves ACTIVE unread and its hold starts; a2's N ends the
			// run. The lone suspect a2 is not the previous target: R13 rule 3
			// passes it over and rule 5 holds a1 (E62) ...
			step{at: 12, in: "a1=timeout a2=N", want: "a1=UNKNOWN a2=ACTIVE* A=Held(a1,27) A.sb=- main=held(a1,27) mgmt=refuse(standby-unavailable)",
				logs: []string{"INFO " + MsgHoldStart + "|node=a1|cause=signal-lost"}},
			// ... and a2, ACTIVE without a latest A, has not ended that hold.
			step{at: 15, want: "a1=UNKNOWN a2=NOT_ACTIVE A=Held(a1,27) A.sb=a2 main=held(a1,27) mgmt=held(a2,27)"},
		)
		if got := holdStartOf(f, "a1"); got != "12" {
			t.Errorf("a1's hold start %s, want 12", got)
		}
		f.run(step{at: 24, want: "A=Held(a1,27)"},
			step{at: 27, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)", logs: []string{"INFO " + MsgHoldEnd}})
	})
	t.Run("a node that is not the target starts no hold", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			// a2 takes over and a1's SEMP fails from 6: a2 is the target
			// from 6.
			step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=connect", want: "a1=ACTIVE* a2=ACTIVE A=Resolved(a2)"},
			// a1 leaves ACTIVE unread, but the hold belongs to the target (E62).
			step{at: 9, want: "a1=UNKNOWN A=Resolved(a2) A.prev=a2", nologs: []string{"INFO " + MsgHoldStart}},
		)
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s, want none: a1 is not the target", got)
		}
		// When the target a2 goes silent in its turn, the hold is a2's.
		f.run(step{at: 12, in: "a2=connect", want: "a2=ACTIVE* A=Resolved(a2)"},
			step{at: 15, want: "a1=UNKNOWN a2=UNKNOWN A=Held(a2,30) main=held(a2,30)"})
		if a1, a2 := holdStartOf(f, "a1"), holdStartOf(f, "a2"); a1 != "-" || a2 != "15" {
			t.Errorf("hold starts a1 %s, a2 %s; want none and 15", a1, a2)
		}
		// Nor does the node that a conflict does not hold: a2 goes silent in
		// a run of conflict rounds, which its kept claim continues.
		g := conflictSC12(t)
		g.run(step{at: 9, in: "a2=timeout"},
			step{at: 12, want: "a2=UNKNOWN A=Held(a1,21,ha-conflict) A.prev=a1", nologs: []string{"INFO " + MsgHoldStart}})
		if got := holdStartOf(g, "a2"); got != "-" {
			t.Errorf("a2's hold start %s, want none: the held target is a1", got)
		}
	})
	t.Run("the hold goes with the target", func(t *testing.T) {
		// The held a1 of a conflict goes silent: its hold starts at 12 and
		// bounds nothing while the conflict lasts (R13 rule 1).
		silent := func(t *testing.T) *fixture {
			t.Helper()
			f := conflictSC12(t)
			f.run(step{at: 9, in: "a1=timeout"}, step{at: 12, want: "a1=UNKNOWN A=Held(a1,21,ha-conflict) A.prev=a1"})
			if got := holdStartOf(f, "a1"); got != "12" {
				t.Fatalf("a1's hold start %s, want 12", got)
			}
			return f
		}
		// From the deadline the site has no previous target (E33) and no rule
		// can hold a1 again: its start is forgotten, in a round ...
		f := silent(t)
		f.run(step{at: 18, want: "A=Held(a1,21,ha-conflict)"}, step{at: 21, want: "a1=UNKNOWN A=Unresolved(ha-conflict) A.prev=-"})
		if got := holdStartOf(f, "a1"); got != "-" {
			t.Errorf("a1's hold start %s after the round at 21, want none", got)
		}
		// ... and at the commit of a reload that puts the deadline behind it.
		g := silent(t)
		g.run(step{at: 13, reload: func(s *Settings) { s.Resolution.Hold = 5 * sec }, want: "a1=UNKNOWN A=Unresolved(ha-conflict) A.prev=-"})
		if got := holdStartOf(g, "a1"); got != "-" {
			t.Errorf("a1's hold start %s after the reload, want none", got)
		}
	})
}

// holdStartOf renders the hold start the store keeps for a node of site a, in
// seconds of the scenario; "-" when it keeps none. A snapshot shows the start
// of the previous target only, so the tests of R14 read the store itself.
func holdStartOf(f *fixture, name model.NodeName) string {
	n := f.store.nodes[model.NodeID{Site: "a", Name: name}]
	if n.holdStart.IsZero() {
		return "-"
	}
	return f.secs(n.holdStart)
}

func TestR15Standby(t *testing.T) {
	notActive := NodeFacts{Name: "a2", Verdict: model.VerdictNotActive}
	a1 := NodeFacts{Name: "a1", Verdict: model.VerdictActive, LatestA: true}
	for name, tc := range map[string]struct {
		result   model.SiteResult
		conflict bool
		nodes    []NodeFacts
		want     model.NodeName
	}{
		"the other node NOT_ACTIVE":   {model.ResolvedResult("a1"), false, []NodeFacts{a1, notActive}, "a2"},
		"of a Held node":              {model.HeldResult("a1", ts(9), model.ReasonSignalLost), false, []NodeFacts{a1, notActive}, "a2"},
		"UNKNOWN is not standby":      {model.ResolvedResult("a1"), false, []NodeFacts{a1, {Name: "a2", Verdict: model.VerdictUnknown}}, ""},
		"EXCLUDED is not standby":     {model.ResolvedResult("a1"), false, []NodeFacts{a1, {Name: "a2", Verdict: model.VerdictExcluded}}, ""},
		"ACTIVE is not standby":       {model.ResolvedResult("a1"), false, []NodeFacts{a1, {Name: "a2", Verdict: model.VerdictActive}}, ""},
		"Unresolved has none":         {model.UnresolvedResult(model.ReasonNoneActive), false, []NodeFacts{a1, notActive}, ""},
		"an HA conflict round, R30.7": {model.HeldResult("a1", ts(9), model.ReasonHAConflict), true, []NodeFacts{a1, notActive}, ""},
		"a one-node site":             {model.ResolvedResult("a1"), false, []NodeFacts{a1}, ""},
	} {
		if got := StandbyOf(tc.result, tc.conflict, tc.nodes); got != tc.want {
			t.Errorf("%s: standby %q, want %q", name, got, tc.want)
		}
	}
}

func TestR17MateView(t *testing.T) {
	p1 := func(role, primary, backup string) model.P1Outcome {
		return model.P1Outcome{Result: model.ResultOK, Role: role, PrimaryActivity: primary, BackupActivity: backup, MateRouterName: " mate \n"}
	}
	for name, tc := range map[string]struct {
		p1   model.P1Outcome
		want model.MateView
	}{
		"local active: the mate is not":   {p1("Primary", "Local Active", "Shutdown"), model.MateView{Known: true, RouterName: "mate"}},
		"mate active":                     {p1("Backup", "Local Active", "Mate Active"), model.MateView{Known: true, Active: true, RouterName: "mate"}},
		"another activity says nothing":   {p1("Primary", "Subscriptions Pending", ""), model.MateView{RouterName: "mate"}},
		"a role without a virtual router": {p1("Monitor", "Mate Active", "Mate Active"), model.MateView{RouterName: "mate"}},
	} {
		if got := MateOf(tc.p1); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
	// The router name is broker text: cut to model.BrokerTextMax bytes.
	long := p1("Primary", "Local Active", "")
	long.MateRouterName = strings.Repeat("m", 2*model.BrokerTextMax)
	if got := MateOf(long).RouterName; got != strings.Repeat("m", model.BrokerTextMax) {
		t.Errorf("a router name of %d bytes, want it cut to %d", len(got), model.BrokerTextMax)
	}
	t.Run("shown and logged, never routed on", func(t *testing.T) {
		f := ha(t)
		f.run(step{at: 0, in: "a1=A a2=N", logs: []string{"INFO " + MsgMate + "|node=a2|mate_active=true", "INFO " + MsgMate + "|node=a1|mate_active=false"}},
			step{at: 3, nologs: []string{"INFO " + MsgMate}})
		// a2 says its mate is active while a1 is unreadable: a1 is held and
		// then refused all the same (SC20, SC48).
		f.run(step{at: 6}, step{at: 9, in: "a1=connect"}, step{at: 12, want: "A=Held(a1,27)"},
			step{at: 27, want: "A=Unresolved(signal-lost) main=refuse(signal-lost)"})
	})
}

func reading(vpn string, v model.VPNValue, current bool, until time.Time) model.Reading {
	kind := model.ReadingText
	return model.Reading{VPNEntry: model.VPNEntry{VPN: model.VPNName(vpn), Kind: kind}, Value: v, Current: current, KeptUntil: until}
}

func TestR18Checks(t *testing.T) {
	okP1 := func(role string) model.P1Outcome { return model.P1Outcome{Result: model.ResultOK, Role: role} }
	node := func(role string, s model.NodeSample, rs ...model.Reading) CheckNode {
		return CheckNode{P1: okP1(role), P1Current: true, Sample: s, Readings: rs, P2aCurrent: true}
	}
	up := reading("orders", model.ValueUp, true, ts(24))
	standby := reading("orders", model.ValueStandby, true, ts(24))
	notUp := reading("orders", model.ValueNotUp, true, ts(24))
	silent := CheckNode{P1: model.P1Outcome{Result: model.ResultTimeout}, P1Current: true}
	t.Run("same-role", func(t *testing.T) {
		for name, tc := range map[string]struct {
			nodes []CheckNode
			want  Judgement
		}{
			"both Primary":       {[]CheckNode{node("Primary", sampleA()), node(" Primary ", sampleA())}, Holds},
			"Primary and Backup": {[]CheckNode{node("Primary", sampleA()), node("Backup", sampleN())}, Clear},
			"both empty":         {[]CheckNode{node("", sampleX()), node("", sampleX())}, Clear},
			"one silent":         {[]CheckNode{node("Primary", sampleA()), silent}, NotJudged},
			"a watchdog round":   {[]CheckNode{{P1: okP1("Primary")}, {P1: okP1("Primary")}}, NotJudged},
			"a one-node site":    {[]CheckNode{node("Primary", sampleA())}, Clear},
		} {
			if got := JudgeSameRole(tc.nodes); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
	})
	t.Run("active-vpn-not-up", func(t *testing.T) {
		a := node("Primary", sampleA(), notUp)
		kept := a
		kept.P2aCurrent = false
		for name, tc := range map[string]struct {
			node *CheckNode
			want Judgement
		}{
			"Local Active and not-up": {&a, Holds},
			"Standby does not count":  {ptr(node("Primary", sampleA(), standby)), Clear},
			"Up":                      {ptr(node("Primary", sampleA(), up)), Clear},
			"a suspect":               {ptr(node("Primary", sampleN(), notUp)), Clear},
			"no reading of the VPN":   {ptr(node("Primary", sampleA())), Clear},
			"a kept reading":          {&kept, NotJudged},
			"P1 silent":               {&silent, NotJudged},
			"no resolved node":        {nil, Clear},
		} {
			if got := JudgeActiveVPNNotUp(tc.node, "orders"); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
	})
	t.Run("inactive-vpn-up", func(t *testing.T) {
		for name, tc := range map[string]struct {
			nodes []CheckNode
			want  Judgement
		}{
			"N reads Up":        {[]CheckNode{node("Primary", sampleA(), up), node("Backup", sampleN(), up)}, Holds},
			"N reads Standby":   {[]CheckNode{node("Backup", sampleN(), standby)}, Holds},
			"N reads Down":      {[]CheckNode{node("Primary", sampleA(), up), node("Backup", sampleN(), notUp)}, Clear},
			"A reads Up":        {[]CheckNode{node("Primary", sampleA(), up)}, Clear},
			"N without reading": {[]CheckNode{node("Backup", sampleN())}, Clear},
			"nobody answered":   {[]CheckNode{silent, silent}, NotJudged},
		} {
			if got := JudgeInactiveVPNUp(tc.nodes, "orders"); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
	})
	t.Run("site-two-nodes-up", func(t *testing.T) {
		for name, tc := range map[string]struct {
			nodes []CheckNode
			want  Judgement
		}{
			"both Up":         {[]CheckNode{node("Primary", sampleA(), up), node("Backup", sampleA(), up)}, Holds},
			"one Up":          {[]CheckNode{node("Primary", sampleA(), up), node("Backup", sampleN(), notUp)}, Clear},
			"one list silent": {[]CheckNode{node("Primary", sampleA(), up), silent}, NotJudged},
			"a one-node site": {[]CheckNode{node("Primary", sampleA(), up)}, Clear},
		} {
			if got := JudgeSiteTwoNodesUp(tc.nodes, "orders"); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
	})
	t.Run("StepCheck and Escalates", func(t *testing.T) {
		c := model.CheckView{Check: model.CheckInactiveVPNUp}
		c = StepCheck(StepCheck(c, Holds), Holds)
		if !c.InForce || c.Rounds != 2 {
			t.Errorf("after two rounds: %+v", c)
		}
		c.ErrorLogged = true
		if got := StepCheck(c, NotJudged); got != c {
			t.Errorf("a round that does not judge changed the state: %+v", got)
		}
		if got := StepCheck(c, Clear); got.InForce || got.Rounds != 0 || got.ErrorLogged {
			t.Errorf("after a clear round: %+v", got)
		}
		if !Escalates(model.CheckInactiveVPNUp) || !Escalates(model.CheckSiteTwoNodesUp) ||
			Escalates(model.CheckActiveVPNNotUp) || Escalates(model.CheckSameRole) {
			t.Errorf("Escalates: wrong set")
		}
	})
	t.Run("semp-outage", func(t *testing.T) {
		a1, a2 := model.NodeID{Site: "a", Name: "a1"}, model.NodeID{Site: "a", Name: "a2"}
		fail := []model.NodeClass{{Node: a1, Class: model.ResultAuth}, {Node: a2, Class: model.ResultBackoff}}
		got := OutageOf(model.SempOutage{}, fail)
		if !got.InForce || len(got.Classes) != 2 || got.Classes[0].Class != model.ResultAuth {
			t.Errorf("outage %+v", got)
		}
		// The classes are those at the start.
		later := OutageOf(got, []model.NodeClass{{Node: a1, Class: model.ResultTLS}, {Node: a2, Class: model.ResultTLS}})
		if !later.InForce || later.Classes[0].Class != model.ResultAuth {
			t.Errorf("outage that lasts: %+v", later)
		}
		// A node without a result yet has not answered: it ends no outage
		// and starts none.
		noResult := []model.NodeClass{{Node: a1, Class: ""}, {Node: a2, Class: model.ResultAuth}}
		if got := OutageOf(later, noResult); !got.InForce || len(got.Classes) != 2 || got.Classes[0].Class != model.ResultAuth {
			t.Errorf("a node without a result ended the outage: %+v", got)
		}
		if got := OutageOf(model.SempOutage{}, noResult); got.InForce || got.Classes != nil {
			t.Errorf("a node without a result started an outage: %+v", got)
		}
		for name, latest := range map[string][]model.NodeClass{
			"one node answers":        {{Node: a1, Class: model.ResultOK}, {Node: a2, Class: model.ResultAuth}},
			"one answers, one is new": {{Node: a1, Class: ""}, {Node: a2, Class: model.ResultOK}},
			"no nodes":                nil,
		} {
			if got := OutageOf(later, latest); got.InForce || got.Classes != nil {
				t.Errorf("%s: %+v, want no outage", name, got)
			}
		}
	})
	t.Run("store: cross-check lines and counters", func(t *testing.T) {
		f := dr22(t)
		// a2, the HA-standby node, reads orders Up: inactive-vpn-up and
		// site-two-nodes-up, WARN first, an ERROR after `fall` rounds in a
		// row, once.
		warn := "WARN " + MsgCrossCheck + "|check=inactive-vpn-up|site=a|vpn=orders"
		last := "ERROR " + MsgCrossCheckLast + "|check=inactive-vpn-up|site=a|vpn=orders"
		f.run(
			step{at: 3, in: "a2=N/Up,Down", want: "orders=dial(a1)", logs: []string{warn, "WARN " + MsgCrossCheck + "|check=site-two-nodes-up"}},
			step{at: 6, logs: []string{last, "ERROR " + MsgCrossCheckLast + "|check=site-two-nodes-up"}, nologs: []string{warn}},
			step{at: 9, nologs: []string{last, warn}},
			step{at: 12, nologs: []string{last, warn}},
			// A round without both answers keeps the state.
			step{at: 15, in: "a2=timeout", nologs: []string{"INFO " + MsgCrossCheckEnd}},
			step{at: 18, in: "a2=N/Down,Down", logs: []string{"INFO " + MsgCrossCheckEnd + "|check=inactive-vpn-up", "INFO " + MsgCrossCheckEnd + "|check=site-two-nodes-up"}},
		)
		if got := f.rec.Counter(model.CounterCrosscheck, "a", "inactive-vpn-up"); got != 4 {
			t.Errorf("crosscheck_total inactive-vpn-up = %v, want 4", got)
		}
		checks := f.store.Snapshot().Checks()
		if len(checks) != 2+2*2*3 {
			t.Errorf("%d checks in the snapshot, want 14", len(checks))
		}
		for _, c := range checks {
			if c.InForce {
				t.Errorf("check still in force: %+v", c)
			}
		}
	})
	t.Run("store: active-vpn-not-up is one WARN and never an ERROR", func(t *testing.T) {
		f := dr11(t)
		warn := "WARN " + MsgCrossCheck + "|check=active-vpn-not-up|site=a|vpn=orders"
		f.run(step{at: 3, in: "a1=A/Down,Standby", logs: []string{warn}}, step{at: 6, nologs: []string{"ERROR", warn}},
			step{at: 9, nologs: []string{"ERROR", warn}}, step{at: 12, nologs: []string{"ERROR"}},
			step{at: 15, in: "a1=A/Up,Standby", logs: []string{"INFO " + MsgCrossCheckEnd + "|check=active-vpn-not-up"}})
		if got := f.rec.Counter(model.CounterCrosscheck, "a", "active-vpn-not-up"); got != 4 {
			t.Errorf("crosscheck_total active-vpn-not-up = %v, want 4", got)
		}
	})
	t.Run("store: a pending round does not end the outage", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect a2=connect", logs: []string{"ERROR " + MsgOutage}},
			step{at: 6, in: "a1=pending a2=pending", nologs: []string{"INFO " + MsgOutageEnd, "ERROR"}},
			step{at: 9, in: "a1=A", logs: []string{"INFO " + MsgOutageEnd}})
	})
}

func ptr(n CheckNode) *CheckNode { return &n }

func TestR4VPNList(t *testing.T) {
	vpns := []model.VPNSpec{{Name: "orders"}, {Name: "audit"}, {Name: "billing"}}
	p2a := model.P2aOutcome{Result: model.ResultOK, Entries: []model.VPNEntry{
		{VPN: "#config-sync", Kind: model.ReadingText, LocalStatus: "Up"},
		{VPN: "orders", Kind: model.ReadingText, LocalStatus: "Up"},
		{VPN: "orders", Kind: model.ReadingText, LocalStatus: "Standby"}, // E27: the first entry wins
		{VPN: "audit", Kind: model.ReadingMalformed},
		{VPN: "billing", Kind: model.ReadingAbsent},
	}}
	got := CurrentReadings(vpns, p2a, ts(3), 21*sec)
	if len(got) != 3 {
		t.Fatalf("%d readings, want one per configured VPN", len(got))
	}
	for i, want := range []struct {
		kind  model.ReadingKind
		value model.VPNValue
	}{{model.ReadingText, model.ValueUp}, {model.ReadingMalformed, model.ValueNotUp}, {model.ReadingAbsent, model.ValueNotUp}} {
		r := got[i]
		if r.VPN != vpns[i].Name || r.Kind != want.kind || r.Value != want.value || !r.Current ||
			!r.LastCurrent.Equal(ts(3)) || !r.KeptUntil.Equal(ts(24)) {
			t.Errorf("reading %d: %+v", i, r)
		}
	}
	// allAbsent is a complete reply without an entry of the broker, as the
	// prober hands it over: every VPN that it asked about is absent (E34).
	allAbsent := model.P2aOutcome{Result: model.ResultOK, Entries: []model.VPNEntry{
		{VPN: "orders", Kind: model.ReadingAbsent}, {VPN: "audit", Kind: model.ReadingAbsent}, {VPN: "billing", Kind: model.ReadingAbsent},
	}}
	t.Run("an empty list is a complete reply, E34", func(t *testing.T) {
		rs := CurrentReadings(vpns, allAbsent, ts(0), 21*sec)
		if len(rs) != 3 {
			t.Fatalf("%d readings, want one per configured VPN", len(rs))
		}
		for _, r := range rs {
			if r.Kind != model.ReadingAbsent || r.Value != model.ValueNotUp {
				t.Errorf("reading %+v, want absent", r)
			}
		}
	})
	t.Run("a VPN that was not asked about has no reading, R27", func(t *testing.T) {
		// The reply answers a request from before the reload that added
		// billing: it says nothing about it.
		rs := CurrentReadings(vpns, model.P2aOutcome{Result: model.ResultOK, Entries: p2a.Entries[:4]}, ts(3), 21*sec)
		if len(rs) != 2 || rs[0].VPN != "orders" || rs[1].VPN != "audit" {
			t.Fatalf("readings %+v, want those of orders and audit", rs)
		}
		if v := SiteValue("a", model.ResolvedResult("a1"), rs, "billing", ts(3)); v.Value != model.ValueNone {
			t.Errorf("site value %+v, want none", v)
		}
		n := CheckNode{P2aCurrent: true, Readings: rs}
		if got := JudgeAbsent([]*CheckNode{&n, &n}, "billing"); got != Clear {
			t.Errorf("JudgeAbsent = %v, want Clear: the brokers were not asked", got)
		}
	})
	t.Run("kept readings and lookups", func(t *testing.T) {
		kept := KeptReadings(got)
		if len(kept) != 3 || kept[0].Current || !got[0].Current || !kept[0].KeptUntil.Equal(ts(24)) {
			t.Errorf("kept %+v", kept)
		}
		if _, ok := FindReading(kept, "nope"); ok {
			t.Errorf("found a reading of a VPN that is not configured")
		}
		if !InForce(kept[0], ts(23)) || InForce(kept[0], ts(24)) || !InForce(got[0], ts(99)) {
			t.Errorf("InForce: wrong edge")
		}
		if !ReadsUp(kept, "orders", ts(23)) || ReadsUp(kept, "orders", ts(24)) || ReadsUp(kept, "audit", ts(0)) || ReadsUp(nil, "orders", ts(0)) {
			t.Errorf("ReadsUp: wrong result")
		}
	})
	t.Run("the absent condition", func(t *testing.T) {
		absent := CheckNode{P2aCurrent: true, Readings: CurrentReadings(vpns, allAbsent, ts(0), 0)}
		present := CheckNode{P2aCurrent: true, Readings: got}
		stale := absent
		stale.P2aCurrent = false
		for name, tc := range map[string]struct {
			resolved []*CheckNode
			vpn      model.VPNName
			want     Judgement
		}{
			"absent at every site":                  {[]*CheckNode{&absent, &absent}, "orders", Holds},
			"present at one site":                   {[]*CheckNode{&absent, &present}, "orders", Clear},
			"a malformed entry is not an absence":   {[]*CheckNode{&present}, "audit", Clear},
			"absent at the only site read (pinned)": {[]*CheckNode{&present}, "billing", Holds},
			"a site without a resolved node, E23":   {[]*CheckNode{&absent, nil}, "orders", NotJudged},
			"a list that did not answer, E23":       {[]*CheckNode{&absent, &stale}, "orders", NotJudged},
			"no site":                               {nil, "orders", NotJudged},
		} {
			if got := JudgeAbsent(tc.resolved, tc.vpn); got != tc.want {
				t.Errorf("%s: %v, want %v", name, got, tc.want)
			}
		}
	})
}

func TestR19SiteValue(t *testing.T) {
	rs := []model.Reading{reading("orders", model.ValueUp, true, ts(24)), reading("audit", model.ValueStandby, false, ts(24))}
	for name, tc := range map[string]struct {
		result model.SiteResult
		rs     []model.Reading
		vpn    model.VPNName
		tick   time.Time
		want   model.VPNSiteValue
	}{
		"the resolved node's current reading": {model.ResolvedResult("a1"), rs, "orders", ts(30), model.VPNSiteValue{Site: "a", Value: model.ValueUp, Node: "a1"}},
		"a held node's kept reading":          {model.HeldResult("a1", ts(24), model.ReasonSignalLost), rs, "audit", ts(23), model.VPNSiteValue{Site: "a", Value: model.ValueStandby, Node: "a1", Kept: true, KeptUntil: ts(24)}},
		"a kept reading that has ended":       {model.ResolvedResult("a1"), rs, "audit", ts(24), model.VPNSiteValue{Site: "a", Value: model.ValueNone}},
		"no resolved node":                    {model.UnresolvedResult(model.ReasonNoneActive), rs, "orders", ts(0), model.VPNSiteValue{Site: "a", Value: model.ValueNone}},
		"a node that never answered P2a":      {model.ResolvedResult("a1"), nil, "orders", ts(0), model.VPNSiteValue{Site: "a", Value: model.ValueNone}},
	} {
		if got := SiteValue("a", tc.result, tc.rs, tc.vpn, tc.tick); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestR20ReadingValue(t *testing.T) {
	for status, want := range map[string]model.VPNValue{
		"Up": model.ValueUp, "Standby": model.ValueStandby, " Up\n": model.ValueUp,
		"Down": model.ValueNotUp, "Disabled": model.ValueNotUp, "Unconfigured": model.ValueNotUp,
		"": model.ValueNotUp, "up": model.ValueNotUp, "STANDBY": model.ValueNotUp, "Up (degraded)": model.ValueNotUp,
	} {
		if got := ReadingValue(model.VPNEntry{VPN: "orders", Kind: model.ReadingText, LocalStatus: status}); got != want {
			t.Errorf("%q: %s, want %s", status, got, want)
		}
	}
	for _, kind := range []model.ReadingKind{model.ReadingAbsent, model.ReadingMalformed} {
		if got := ReadingValue(model.VPNEntry{VPN: "orders", Kind: kind, LocalStatus: "Up"}); got != model.ValueNotUp {
			t.Errorf("kind %v: %s, want not-up", kind, got)
		}
	}
}

// vsite builds one site of a VPN input.
func vsite(name string, v model.VPNValue, result model.SiteResult) VPNSite {
	return VPNSite{Name: model.SiteName(name), Value: model.VPNSiteValue{Site: model.SiteName(name), Value: v}, Result: result}
}

func TestR21(t *testing.T) {
	resolved := model.ResolvedResult("n")
	in := func(a, b VPNSite) VPNInput {
		return VPNInput{Sites: []VPNSite{a, b}, Tick: ts(3), Hold: 15 * sec, Fall: 2}
	}
	t.Run("rule1", func(t *testing.T) {
		i := in(vsite("a", model.ValueUp, resolved), vsite("b", model.ValueUp, resolved))
		i.Sites[0].Value.Kept = true
		i.Last, i.HasLast, i.Settled = model.VPNResult{ActiveSite: "a", StandbySite: "b"}, true, true
		out := ResolveVPN(i)
		r := out.Result
		if r.ActiveSite != "a" || r.StandbySite != "b" || !r.ConflictHeld || !r.Deadline.Equal(ts(18)) || r.Reason != "" ||
			!strings.Contains(r.Detail, "the value of site a is kept") || !strings.Contains(r.Detail, "site a is held until") {
			t.Errorf("result %+v, want the held picture until 18", r)
		}
		if out.Rule != 1 || !out.Conflict || !out.Opened || !out.InRun || out.Episode.HeldActive != "a" || out.Episode.HeldStandby != "b" {
			t.Errorf("outcome %+v", out)
		}
		// The held picture keeps the mark, and it was not what was missing.
		if !out.Settled || out.NotSettled {
			t.Errorf("mark %v, not settled %v; want the mark kept", out.Settled, out.NotSettled)
		}
		// The VPN was not seen settled: site a was served, but no round of
		// the run had a current reading other than Up at site b beside it.
		// dr-conflict at once (R30 point 2, H41, E64).
		i.Settled = false
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || out.Result.ActiveSite != "" || !out.Opened ||
			out.Episode.HeldActive != "" || !out.NotSettled || out.Settled {
			t.Errorf("outcome %+v, want dr-conflict with nothing held and the missing mark reported", out)
		}
		// The same for a conflict that returns while the episode is open.
		i.Episode.Episode = model.Episode{Open: true, Opened: ts(-3), Deadline: ts(12), LastConflict: ts(-3), RoundsSince: 1}
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || !out.Returned || !out.NotSettled || out.Episode.HeldActive != "" {
			t.Errorf("outcome %+v, want dr-conflict, returned with nothing held", out)
		}
		i.Settled = true
		if out := ResolveVPN(i); !out.Result.ConflictHeld || !out.Result.Deadline.Equal(ts(12)) || !out.Returned || out.NotSettled {
			t.Errorf("outcome %+v, want the held picture until 12, returned", out)
		}
		// A conflict round without the mark is never a dial (E64): inside a
		// run, with a held picture and the deadline ahead, the hold still
		// needs the mark. A constructed state, as for a site (TestR13).
		i.InRun, i.Episode.HeldActive, i.Episode.HeldStandby = true, "a", "b"
		i.Last = model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(12)}
		if out := ResolveVPN(i); !out.Result.ConflictHeld || out.Opened || out.Returned || !out.Settled {
			t.Errorf("outcome %+v, want the held picture inside the run", out)
		}
		i.Settled = false
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || out.Result.ActiveSite != "" || out.Opened || out.Returned || out.Settled {
			t.Errorf("outcome %+v, want dr-conflict inside the run", out)
		}
		// Nothing served before: refused at once, and the mark is not what
		// is missing.
		i.InRun, i.Episode, i.Settled = false, model.VPNEpisode{}, true
		i.HasLast = false
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || out.Result.ActiveSite != "" || !out.Opened ||
			!strings.HasPrefix(out.Result.Detail, conflictDetail) || out.NotSettled {
			t.Errorf("outcome %+v, want dr-conflict", out)
		}
		// The last result named no active site: nothing held.
		i.Last, i.HasLast = model.VPNResult{Reason: model.ReasonVPNNotUp}, true
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || out.Episode.HeldActive != "" || out.NotSettled {
			t.Errorf("outcome %+v, want dr-conflict", out)
		}
	})
	t.Run("rule1 through the nodes of an HA conflict, R30 point 9", func(t *testing.T) {
		a := vsite("a", model.ValueNone, model.UnresolvedResult(model.ReasonHAConflict))
		a.ConflictUp = true
		if out := ResolveVPN(in(a, vsite("b", model.ValueUp, resolved))); !out.Conflict || out.Rule != 1 {
			t.Errorf("outcome %+v, want a conflict", out)
		}
		a.ConflictUp = false
		if out := ResolveVPN(in(a, vsite("b", model.ValueUp, resolved))); out.Conflict || out.Result.ActiveSite != "b" {
			t.Errorf("outcome %+v, want site b", out)
		}
	})
	t.Run("rule2", func(t *testing.T) {
		for name, tc := range map[string]struct {
			a, b            VPNSite
			active, standby model.SiteName
		}{
			"Up / Standby": {vsite("a", model.ValueUp, resolved), vsite("b", model.ValueStandby, resolved), "a", "b"},
			"Standby / Up": {vsite("a", model.ValueStandby, resolved), vsite("b", model.ValueUp, resolved), "b", "a"},
			"Up / not-up":  {vsite("a", model.ValueUp, resolved), vsite("b", model.ValueNotUp, resolved), "a", ""},
			"none / Up":    {vsite("a", model.ValueNone, model.UnresolvedResult(model.ReasonSignalLost)), vsite("b", model.ValueUp, resolved), "b", ""},
		} {
			out := ResolveVPN(in(tc.a, tc.b))
			if out.Rule != 2 || out.Conflict || out.Result.ActiveSite != tc.active || out.Result.StandbySite != tc.standby ||
				out.Result.Reason != "" || out.Result.ConflictHeld {
				t.Errorf("%s: outcome %+v", name, out)
			}
		}
	})
	t.Run("rule3", func(t *testing.T) {
		none := func(name string, r model.SiteResult) VPNSite { return vsite(name, model.ValueNone, r) }
		for name, tc := range map[string]struct {
			a, b VPNSite
			want model.RefusalReason
		}{
			"the site's reason":                 {none("a", model.UnresolvedResult(model.ReasonNoneActive)), vsite("b", model.ValueStandby, resolved), model.ReasonNoneActive},
			"a resolved node without a reading": {none("a", resolved), vsite("b", model.ValueNotUp, resolved), model.ReasonSignalLost},
			"ha-conflict before signal-lost":    {none("a", model.UnresolvedResult(model.ReasonSignalLost)), none("b", model.UnresolvedResult(model.ReasonHAConflict)), model.ReasonHAConflict},
			"signal-lost before none-active":    {none("a", model.UnresolvedResult(model.ReasonNoneActive)), none("b", model.UnresolvedResult(model.ReasonSignalLost)), model.ReasonSignalLost},
			"the first of two equal reasons":    {none("a", model.UnresolvedResult(model.ReasonNoneActive)), none("b", model.UnresolvedResult(model.ReasonNoneActive)), model.ReasonNoneActive},
		} {
			out := ResolveVPN(in(tc.a, tc.b))
			if out.Rule != 3 || out.Result.Reason != tc.want || out.Result.ActiveSite != "" {
				t.Errorf("%s: outcome %+v, want %s", name, out, tc.want)
			}
			if !strings.Contains(out.Result.Detail, "site a") || !strings.Contains(out.Result.Detail, "site b") {
				t.Errorf("%s: the detail does not name both sites: %q", name, out.Result.Detail)
			}
		}
	})
	t.Run("rule4", func(t *testing.T) {
		for name, tc := range map[string]struct {
			a, b model.VPNValue
			want model.RefusalReason
		}{
			"Standby / Standby": {model.ValueStandby, model.ValueStandby, model.ReasonNoneActive},
			"Standby / not-up":  {model.ValueStandby, model.ValueNotUp, model.ReasonVPNNotUp},
			"not-up / not-up":   {model.ValueNotUp, model.ValueNotUp, model.ReasonVPNNotUp},
		} {
			out := ResolveVPN(in(vsite("a", tc.a, resolved), vsite("b", tc.b, resolved)))
			if out.Rule != 4 || out.Result.Reason != tc.want {
				t.Errorf("%s: outcome %+v, want %s", name, out, tc.want)
			}
		}
	})
	t.Run("the episode of a VPN", func(t *testing.T) {
		open := model.VPNEpisode{Episode: model.Episode{Open: true, Opened: ts(-30), Deadline: ts(-15), LastConflict: ts(-12), RoundsSince: 2}, HeldActive: "a"}
		i := in(vsite("a", model.ValueUp, resolved), vsite("b", model.ValueStandby, resolved))
		i.Episode, i.InRun = open, true
		out := ResolveVPN(i)
		if !out.Closed || out.Episode.Open || out.InRun || out.Episode.HeldActive != "" {
			t.Errorf("outcome %+v, want the episode closed", out)
		}
		// A re-evaluation is not a round.
		i.Reeval = true
		if out := ResolveVPN(i); out.Closed || !out.InRun || out.Episode.RoundsSince != 2 {
			t.Errorf("re-evaluation: %+v", out)
		}
		i = in(vsite("a", model.ValueUp, resolved), vsite("b", model.ValueUp, resolved))
		i.Episode, i.Reeval = open, true
		i.Last, i.HasLast = model.VPNResult{ActiveSite: "a"}, true
		if out := ResolveVPN(i); out.Result.Reason != model.ReasonDRConflict || out.Episode.HeldActive != "" || out.Opened || out.Returned || out.InRun {
			t.Errorf("conflict re-evaluation: %+v", out)
		}
	})
}

func TestR22PinnedVPN(t *testing.T) {
	resolved := model.ResolvedResult("n")
	pinned := func(a, b VPNSite) VPNOutcome {
		return ResolveVPN(VPNInput{Pinned: "a", Sites: []VPNSite{a, b}, Tick: ts(3), Hold: 15 * sec, Fall: 2})
	}
	t.Run("Up at the pinned site, whatever the other reads", func(t *testing.T) {
		for _, other := range []model.VPNValue{model.ValueUp, model.ValueStandby, model.ValueNotUp, model.ValueNone} {
			out := pinned(vsite("a", model.ValueUp, resolved), vsite("b", other, resolved))
			if out.Result.ActiveSite != "a" || out.Result.StandbySite != "" || out.Conflict || out.Rule != 0 {
				t.Errorf("other %s: outcome %+v, want site a, no standby site, no conflict", other, out)
			}
		}
	})
	t.Run("not Up at the pinned site", func(t *testing.T) {
		for name, tc := range map[string]struct {
			a    VPNSite
			want model.RefusalReason
		}{
			"Standby":                 {vsite("a", model.ValueStandby, resolved), model.ReasonVPNNotUp},
			"not-up":                  {vsite("a", model.ValueNotUp, resolved), model.ReasonVPNNotUp},
			"none: the site's reason": {vsite("a", model.ValueNone, model.UnresolvedResult(model.ReasonHAConflict)), model.ReasonHAConflict},
			"none: no reading":        {vsite("a", model.ValueNone, resolved), model.ReasonSignalLost},
		} {
			if out := pinned(tc.a, vsite("b", model.ValueUp, resolved)); out.Result.Reason != tc.want || out.Result.ActiveSite != "" {
				t.Errorf("%s: outcome %+v, want %s", name, out, tc.want)
			}
		}
	})
	t.Run("a pinned site the group does not have", func(t *testing.T) {
		out := ResolveVPN(VPNInput{Pinned: "z", Sites: []VPNSite{vsite("a", model.ValueUp, resolved)}, Tick: ts(3)})
		if out.Result.Reason != model.ReasonSignalLost || !strings.Contains(out.Result.Detail, "z") {
			t.Errorf("outcome %+v, want signal-lost naming the site", out)
		}
	})
	t.Run("store", func(t *testing.T) {
		set := dr22Settings()
		set.VPNs[0].PinnedSite = "a"
		f := newFixture(t, set)
		f.steady("a1=A/Up,Standby a2=N/Down,Down b1=A/Up,Up b2=N/Up,Down")
		// No conflict; no standby site; the cross-checks apply to the
		// pinned site only, so b2's Up is not reported.
		f.run(step{at: 3, want: "@orders.val=Up/Up @orders=A/- @orders.open=false orders=dial(a1) orders.as=dial(a2) orders.sa=refuse(standby-unavailable)",
			nologs: []string{"ERROR", "WARN"}},
			step{at: 6, in: "a1=A/Down,Standby", want: "@orders=refuse(vpn-not-up) orders=refuse(vpn-not-up)"},
			step{at: 9, in: "a1=connect a2=connect"}, step{at: 12, want: "A=Held(a1,27) orders=refuse(vpn-not-up)"},
			step{at: 27, want: "@orders=refuse(signal-lost) orders=refuse(signal-lost)"})
		v, _ := f.store.Snapshot().VPN("orders")
		if v.PinnedSite != "a" {
			t.Errorf("pinned site %q in the snapshot", v.PinnedSite)
		}
		for _, c := range f.store.Snapshot().Checks() {
			if c.VPN == "orders" && c.Site == "b" {
				t.Errorf("a cross-check of the pinned VPN at the other site: %+v", c)
			}
		}
	})
}

func TestR23(t *testing.T) {
	a1, a2 := model.NodeID{Site: "a", Name: "a1"}, model.NodeID{Site: "a", Name: "a2"}
	b1 := model.NodeID{Site: "b", Name: "b1"}
	up := model.VPNSiteValue{Site: "a", Value: model.ValueUp, Node: "a1"}
	siteA := SiteSide{Name: "a", Result: model.ResolvedResult("a1"), Standby: "a2", Value: up}
	siteB := SiteSide{Name: "b", Result: model.ResolvedResult("b1"), Value: model.VPNSiteValue{Site: "b", Value: model.ValueStandby, Node: "b1"}}
	picture := model.VPNResult{ActiveSite: "a", StandbySite: "b", Detail: "d"}
	isDial := func(t *testing.T, o model.RouteOutcome, node model.NodeID, deadline time.Time, cause model.RefusalReason, hold bool) {
		t.Helper()
		if !o.IsDial() || o.Node != node || !o.Deadline.Equal(deadline) || o.OnHold != hold ||
			(!deadline.IsZero() && o.DeadlineCause() != cause) {
			t.Errorf("outcome %+v, want dial %s until %s (%s), hold %v", o, node, deadline, cause, hold)
		}
	}
	refuses := func(t *testing.T, o model.RouteOutcome, reason model.RefusalReason) {
		t.Helper()
		if o.IsDial() || o.Reason != reason {
			t.Errorf("outcome %+v, want refuse %s", o, reason)
		}
	}
	t.Run("row1", func(t *testing.T) {
		refuses(t, ApplyStarting(model.RefuseOutcome(model.ReasonSignalLost).WithDetail("x"), true), model.ReasonStarting)
		refuses(t, ApplyStarting(model.RefuseOutcome(model.ReasonHAConflict), true), model.ReasonStarting)
		refuses(t, ApplyStarting(model.RefuseOutcome(model.ReasonSignalLost), false), model.ReasonSignalLost)
		// A route that resolves to a dial is served during warm-up.
		isDial(t, ApplyStarting(model.DialOutcome(a1, time.Time{}, ""), true), a1, time.Time{}, "", false)
	})
	t.Run("row2", func(t *testing.T) {
		for _, s := range model.AllSlots() {
			refuses(t, SlotOutcome(s, model.VPNResult{Reason: model.ReasonDRConflict}, SiteSide{}, SiteSide{}), model.ReasonDRConflict)
		}
	})
	t.Run("row3", func(t *testing.T) {
		for _, r := range []model.RefusalReason{model.ReasonSignalLost, model.ReasonNoneActive, model.ReasonVPNNotUp, model.ReasonHAConflict} {
			for _, s := range model.AllSlots() {
				refuses(t, SlotOutcome(s, model.VPNResult{Reason: r}, SiteSide{}, SiteSide{}), r)
			}
		}
	})
	t.Run("row4", func(t *testing.T) {
		noStandby := model.VPNResult{ActiveSite: "a"}
		refuses(t, SlotOutcome(model.SlotStandbyActive, noStandby, siteA, SiteSide{}), model.ReasonStandbyUnavailable)
		refuses(t, SlotOutcome(model.SlotStandbyStandby, noStandby, siteA, SiteSide{}), model.ReasonStandbyUnavailable)
		isDial(t, SlotOutcome(model.SlotActiveActive, noStandby, siteA, SiteSide{}), a1, time.Time{}, "", false)
		// ha mode has no standby site.
		set := haSettings()
		set.Listeners = append(set.Listeners, route("dr", "", "standby", model.SelectorActive))
		f := newFixture(t, set)
		f.steady("a1=A a2=N")
		f.run(step{at: 3, want: "dr=refuse(standby-unavailable) main=dial(a1)"})
	})
	t.Run("row5", func(t *testing.T) {
		for _, r := range []model.RefusalReason{model.ReasonSignalLost, model.ReasonNoneActive, model.ReasonHAConflict} {
			side := SiteSide{Name: "a", Result: model.UnresolvedResult(r), Standby: "a2"}
			refuses(t, NodeOutcome(model.SelectorActive, side), r)
			refuses(t, NodeOutcome(model.SelectorStandby, side), r)
		}
		// A VPN slot meets it only during a DR conflict hold whose held
		// site is Unresolved(ha-conflict).
		held := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(27)}
		gone := SiteSide{Name: "a", Result: model.UnresolvedResult(model.ReasonHAConflict)}
		refuses(t, SlotOutcome(model.SlotActiveActive, held, gone, siteB), model.ReasonHAConflict)
		refuses(t, SlotOutcome(model.SlotActiveStandby, held, gone, siteB), model.ReasonHAConflict)
		isDial(t, SlotOutcome(model.SlotStandbyActive, held, gone, siteB), b1, ts(27), model.ReasonDRConflict, true)
	})
	t.Run("row6", func(t *testing.T) {
		alone := SiteSide{Name: "a", Result: model.ResolvedResult("a1"), Value: up}
		refuses(t, NodeOutcome(model.SelectorStandby, alone), model.ReasonStandbyUnavailable)
		refuses(t, SlotOutcome(model.SlotActiveStandby, picture, alone, siteB), model.ReasonStandbyUnavailable)
		refuses(t, SlotOutcome(model.SlotStandbyStandby, picture, siteA, siteB), model.ReasonStandbyUnavailable)
	})
	t.Run("row7", func(t *testing.T) {
		isDial(t, NodeOutcome(model.SelectorActive, siteA), a1, time.Time{}, "", false)
		isDial(t, NodeOutcome(model.SelectorStandby, siteA), a2, time.Time{}, "", false)
		isDial(t, SlotOutcome(model.SlotActiveActive, picture, siteA, siteB), a1, time.Time{}, "", false)
		isDial(t, SlotOutcome(model.SlotActiveStandby, picture, siteA, siteB), a2, time.Time{}, "", false)
		isDial(t, SlotOutcome(model.SlotStandbyActive, picture, siteA, siteB), b1, time.Time{}, "", false)
	})
	t.Run("row8", func(t *testing.T) {
		heldA := siteA
		heldA.Result = model.HeldResult("a1", ts(24), model.ReasonSignalLost)
		isDial(t, NodeOutcome(model.SelectorActive, heldA), a1, ts(24), model.ReasonSignalLost, true)
		isDial(t, NodeOutcome(model.SelectorStandby, heldA), a2, ts(24), model.ReasonSignalLost, true)
		isDial(t, SlotOutcome(model.SlotActiveActive, picture, heldA, siteB), a1, ts(24), model.ReasonSignalLost, true)
		// The hold of the active site bounds the standby-site slots too: from
		// its end the VPN has no active site (R21 rule 3, R24).
		isDial(t, SlotOutcome(model.SlotStandbyActive, picture, heldA, siteB), b1, ts(24), model.ReasonSignalLost, true)
		conflictA := siteA
		conflictA.Result = model.HeldResult("a1", ts(21), model.ReasonHAConflict)
		isDial(t, SlotOutcome(model.SlotStandbyActive, picture, conflictA, siteB), b1, ts(21), model.ReasonHAConflict, true)
		// A kept reading at the active site bounds every slot (R29).
		keptA := siteA
		keptA.Value.Kept, keptA.Value.KeptUntil = true, ts(21)
		isDial(t, SlotOutcome(model.SlotActiveActive, picture, keptA, siteB), a1, ts(21), model.ReasonSignalLost, false)
		isDial(t, SlotOutcome(model.SlotStandbyActive, picture, keptA, siteB), b1, ts(21), model.ReasonSignalLost, false)
		keptB := siteB
		keptB.Value.Kept, keptB.Value.KeptUntil = true, ts(18)
		isDial(t, SlotOutcome(model.SlotStandbyActive, picture, keptA, keptB), b1, ts(18), model.ReasonSignalLost, false)
		isDial(t, SlotOutcome(model.SlotActiveActive, picture, siteA, keptB), a1, time.Time{}, "", false)
		// A VPN conflict hold.
		held := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(18)}
		isDial(t, SlotOutcome(model.SlotActiveStandby, held, siteA, siteB), a2, ts(18), model.ReasonDRConflict, true)
		isDial(t, SlotOutcome(model.SlotActiveActive, held, heldA, siteB), a1, ts(18), model.ReasonDRConflict, true)
		// During it the held site's own hold of R14 still bounds the
		// standby-site slots (R30 point 4), but its HA conflict hold does not:
		// the site counts Up through the nodes of its conflict past that
		// deadline (R30 point 9, SC69).
		later := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(27)}
		isDial(t, SlotOutcome(model.SlotStandbyActive, later, heldA, siteB), b1, ts(24), model.ReasonSignalLost, true)
		isDial(t, SlotOutcome(model.SlotStandbyActive, later, conflictA, siteB), b1, ts(27), model.ReasonDRConflict, true)
		// Nor does the end of a kept reading of that site.
		keptConflictA := conflictA
		keptConflictA.Value.Kept, keptConflictA.Value.KeptUntil = true, ts(21)
		isDial(t, SlotOutcome(model.SlotStandbyActive, later, keptConflictA, siteB), b1, ts(27), model.ReasonDRConflict, true)
	})
	t.Run("a standby site whose kept reading has ended", func(t *testing.T) {
		// A kept result whose reading of the standby site a reload has ended
		// (E59): the standby-site slots refuse, the active site stays served.
		gone := siteB
		gone.Value = model.VPNSiteValue{Site: "b", Value: model.ValueNone}
		refuses(t, SlotOutcome(model.SlotStandbyActive, picture, siteA, gone), model.ReasonSignalLost)
		refuses(t, SlotOutcome(model.SlotStandbyStandby, picture, siteA, gone), model.ReasonSignalLost)
		isDial(t, SlotOutcome(model.SlotActiveActive, picture, siteA, gone), a1, time.Time{}, "", false)
		// During a conflict hold a standby site in an HA conflict counts Up
		// through its other node: the slot follows the picture (R30 point 9).
		held := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(27)}
		conflictB := gone
		conflictB.Result = model.HeldResult("b1", ts(21), model.ReasonHAConflict)
		isDial(t, SlotOutcome(model.SlotStandbyActive, held, siteA, conflictB), b1, ts(21), model.ReasonHAConflict, true)
	})
	t.Run("the default slot dials only a node that reads Up, R19", func(t *testing.T) {
		// The held active site counts Up only through the other node of
		// its HA conflict.
		conflictA := SiteSide{Name: "a", Result: model.HeldResult("a1", ts(21), model.ReasonHAConflict),
			Value: model.VPNSiteValue{Site: "a", Value: model.ValueNotUp, Node: "a1"}}
		held := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(27)}
		refuses(t, SlotOutcome(model.SlotActiveActive, held, conflictA, siteB), model.ReasonHAConflict)
		// A kept result whose reading a reload has ended (E59): every slot
		// rests on the active site's value, so none dials, also during a DR
		// conflict hold whose held site is in no HA conflict (R30 point 4).
		ended := SiteSide{Name: "a", Result: model.ResolvedResult("a1"), Standby: "a2", Value: model.VPNSiteValue{Site: "a", Value: model.ValueNone}}
		for _, s := range model.AllSlots() {
			refuses(t, SlotOutcome(s, picture, ended, siteB), model.ReasonSignalLost)
			refuses(t, SlotOutcome(s, held, ended, siteB), model.ReasonSignalLost)
		}
		// The reading of another node than the one dialled.
		other := siteA
		other.Value.Node = "a2"
		refuses(t, SlotOutcome(model.SlotActiveActive, picture, other, siteB), model.ReasonSignalLost)
		// The standby-node slot does not check the reading.
		isDial(t, SlotOutcome(model.SlotActiveStandby, picture, other, siteB), a2, time.Time{}, "", false)
	})
	t.Run("a named site uses rows 1 and 5 to 8 only", func(t *testing.T) {
		f := newFixture(t, dr21Settings())
		f.run(
			// Row 1.
			step{at: 0, in: steadyDR21, want: "sitea=refuse(starting) sitea.sb=refuse(starting)"},
			step{at: 3, want: "sitea=dial(a1) sitea.sb=dial(a2)"},
			// No VPN row and no role read of a VPN: orders is Up at neither
			// site and audit is in a DR conflict hold, which gives the
			// named-site routes no deadline.
			step{at: 6, in: "a1=A/Down,Up b1=A/Down,Up", want: "orders=refuse(vpn-not-up) @audit=held(B/A,21) sitea=dial(a1) sitea.sb=dial(a2)"},
			// Row 6, then rows 8 and 5.
			step{at: 9, in: "a2=timeout"}, step{at: 12, want: "sitea=dial(a1) sitea.sb=refuse(standby-unavailable)"},
			step{at: 15, in: "a1=timeout"}, step{at: 18, want: "sitea=held(a1,33) sitea.sb=refuse(standby-unavailable)"},
			step{at: 33, want: "sitea=refuse(signal-lost) sitea.sb=refuse(signal-lost)"},
		)
	})
	t.Run("SlotsOf and SelectionOf", func(t *testing.T) {
		called := map[model.SiteName]int{}
		side := func(name model.SiteName) SiteSide {
			called[name]++
			if name == "a" {
				return siteA
			}
			return siteB
		}
		slots := SlotsOf(picture, side)
		isDial(t, slots[model.SlotActiveActive], a1, time.Time{}, "", false)
		isDial(t, slots[model.SlotActiveStandby], a2, time.Time{}, "", false)
		isDial(t, slots[model.SlotStandbyActive], b1, time.Time{}, "", false)
		refuses(t, slots[model.SlotStandbyStandby], model.ReasonStandbyUnavailable)
		if called["a"] != 1 || called["b"] != 1 {
			t.Errorf("sides read %v, want each site once", called)
		}
		for _, o := range SlotsOf(model.VPNResult{Reason: model.ReasonVPNNotUp}, side) {
			refuses(t, o, model.ReasonVPNNotUp)
		}
		if len(called) != 2 || called["a"] != 1 {
			t.Errorf("a result without sites read a side: %v", called)
		}
		for name, tc := range map[string]struct {
			mode model.Mode
			spec model.RouteSpec
			want Selection
		}{
			"dr default target":  {model.ModeDR, model.RouteSpec{VPN: "orders"}, Selection{Kind: SelectSlot, VPN: "orders", Slot: model.SlotActiveActive}},
			"dr standby/standby": {model.ModeDR, model.RouteSpec{VPN: "orders", Target: model.Target{Site: "standby", Node: model.SelectorStandby}}, Selection{Kind: SelectSlot, VPN: "orders", Slot: model.SlotStandbyStandby}},
			"dr named site":      {model.ModeDR, model.RouteSpec{VPN: "orders", Target: model.Target{Site: "b", Node: model.SelectorStandby}}, Selection{Kind: SelectSite, Site: "b", Node: model.SelectorStandby}},
			"ha default target":  {model.ModeHA, model.RouteSpec{}, Selection{Kind: SelectSite, Site: "only", Node: model.SelectorActive}},
			"ha standby node":    {model.ModeHA, model.RouteSpec{Target: model.Target{Site: "active", Node: model.SelectorStandby}}, Selection{Kind: SelectSite, Site: "only", Node: model.SelectorStandby}},
			"ha standby site":    {model.ModeHA, model.RouteSpec{Target: model.Target{Site: "standby", Node: model.SelectorActive}}, Selection{Kind: SelectNoStandbySite}},
		} {
			if got := SelectionOf(tc.mode, "only", tc.spec); got != tc.want {
				t.Errorf("%s: %+v, want %+v", name, got, tc.want)
			}
		}
	})
}

// TestR24Deadlines: one deadline and one cause per outcome, the earliest,
// and the conflict reason on a tie (E42).
func TestR24Deadlines(t *testing.T) {
	sl := func(s int) Deadline { return Deadline{At: ts(s), Cause: model.ReasonSignalLost} }
	ha := func(s int) Deadline { return Deadline{At: ts(s), Cause: model.ReasonHAConflict} }
	dr := func(s int) Deadline { return Deadline{At: ts(s), Cause: model.ReasonDRConflict} }
	for name, tc := range map[string]struct {
		ds   []Deadline
		want Deadline
		ok   bool
	}{
		"none":                             {nil, Deadline{}, false},
		"the earliest":                     {[]Deadline{dr(27), sl(24)}, sl(24), true},
		"the earliest, other order":        {[]Deadline{sl(24), dr(21)}, dr(21), true},
		"a tie gives the conflict reason":  {[]Deadline{sl(24), dr(24), sl(24)}, dr(24), true},
		"a tie with ha-conflict":           {[]Deadline{sl(21), ha(21)}, ha(21), true},
		"ha-conflict keeps a tie it leads": {[]Deadline{ha(21), sl(21)}, ha(21), true},
		"dr-conflict before ha-conflict":   {[]Deadline{ha(21), dr(21)}, dr(21), true},
	} {
		got, ok := Earliest(tc.ds)
		if ok != tc.ok || !got.At.Equal(tc.want.At) || got.Cause != tc.want.Cause {
			t.Errorf("%s: %+v %v, want %+v %v", name, got, ok, tc.want, tc.ok)
		}
	}
	t.Run("a connection is judged against the clock", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=connect"}, step{at: 6, want: "main=held(a1,21)"}, step{at: 18, want: "main=held(a1,21)"},
			step{at: 20.9, clock: true, decide: "main=held(a1,21) mgmt=held(a2,21)"},
			step{at: 21, clock: true, want: "main=held(a1,21)", decide: "main=refuse(signal-lost) mgmt=refuse(signal-lost)"})
	})
}

func TestR29KeptReadings(t *testing.T) {
	if KeepFor(2, 3*sec, 15*sec) != 21*sec || KeepFor(5, 2*sec, 0) != 10*sec {
		t.Errorf("KeepFor: wrong sum")
	}
	// A reload lowers an end, never raises it (E38).
	if got := LowerEnd(ts(21), ts(0), 12*sec); !got.Equal(ts(12)) {
		t.Errorf("lowered end %s, want 12", got)
	}
	if got := LowerEnd(ts(21), ts(0), 66*sec); !got.Equal(ts(21)) {
		t.Errorf("an end was raised to %s", got)
	}
	t.Run("hold 15s to 60s to 30s keeps the first end", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/timeout", want: "@orders.val=Up~21/Standby"},
			step{at: 4, reload: func(s *Settings) { s.Resolution.Hold = 60 * sec }, want: "@orders.val=Up~21/Standby"},
			step{at: 5, reload: func(s *Settings) { s.Resolution.Hold = 30 * sec }, want: "@orders.val=Up~21/Standby"},
			step{at: 18, want: "orders=dial(a1,21)"}, step{at: 21, want: "@orders.val=none/Standby orders=refuse(signal-lost)"})
	})
	t.Run("the end is set by the values in force at the last current round", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/timeout", want: "@orders.val=Up~21/Standby"},
			// A shorter hold lowers the end to 0 + 6 + 6.
			step{at: 4, reload: func(s *Settings) { s.Resolution.Hold = 6 * sec }, want: "@orders.val=Up~12/Standby orders=dial(a1,12)"},
			// A longer one does not raise it.
			step{at: 5, reload: func(s *Settings) { s.Resolution.Hold = 60 * sec }, want: "@orders.val=Up~12/Standby"},
			step{at: 9, want: "orders=dial(a1,12)"},
			step{at: 12, want: "@orders.val=none/Standby orders=refuse(signal-lost)"},
			// A current round stores the end with the new values: 15 + 6 + 60.
			step{at: 15, in: "a1=A/Up,Standby"}, step{at: 18, in: "a1=A/timeout", want: "@orders.val=Up~81/Standby"})
		n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		if len(n.Readings) != 2 || n.Readings[0].Current || !n.Readings[0].LastCurrent.Equal(f.at(15)) {
			t.Errorf("readings %+v", n.Readings)
		}
		if got := f.gauge(model.GaugeVPNSiteValueKept, "orders", "a"); got != 1 {
			t.Errorf("vpn_site_value_kept = %v, want 1", got)
		}
	})
	t.Run("a reload that lowers the end to the tick or before it refuses every slot", func(t *testing.T) {
		// The VPN keeps the result of the last round, site a active, but the
		// kept Up it rests on has ended: no slot dials until the next round
		// gives R21 rule 3 (E59), the standby-site slots included.
		const refused = "orders=refuse(signal-lost) orders.as=refuse(signal-lost) orders.sa=refuse(signal-lost) orders.ss=refuse(signal-lost)"
		// The end was 0 + 6 + 15; the tick of the last round is 12.
		for name, hold := range map[string]time.Duration{"to the tick": 6 * sec, "before the tick": 0} {
			t.Run(name, func(t *testing.T) {
				f := dr22(t)
				f.run(step{at: 3, in: "a1=A/timeout", want: "@orders.val=Up~21/Standby orders=dial(a1,21) orders.as=dial(a2,21) orders.sa=dial(b1,21) orders.ss=dial(b2,21)"},
					step{at: 6}, step{at: 9}, step{at: 12, want: "orders=dial(a1,21) orders.sa=dial(b1,21)"},
					step{at: 13, reload: func(s *Settings) { s.Resolution.Hold = hold },
						want: "A=Resolved(a1) @orders.val=none/Standby @orders=A/B " + refused, decide: refused},
					step{at: 15, want: "A=Resolved(a1) @orders.val=none/Standby @orders=refuse(signal-lost) " + refused})
			})
		}
	})
	t.Run("a reload that ends the kept Standby refuses the standby-site slots", func(t *testing.T) {
		// b1's VPN list fails from 3 on: B's Standby is kept until 0 + 6 + 15.
		// A reload lowers that end to the tick of the last round, 12, or
		// before it; the next round gives R23 row 4.
		const refused = "orders=dial(a1) orders.as=dial(a2) orders.sa=refuse(signal-lost) orders.ss=refuse(signal-lost)"
		for name, hold := range map[string]time.Duration{"to the tick": 6 * sec, "before the tick": 0} {
			t.Run(name, func(t *testing.T) {
				f := dr22(t)
				f.run(step{at: 3, in: "b1=A/timeout", want: "@orders.val=Up/Standby~21 orders.sa=dial(b1,21) orders.ss=dial(b2,21)"},
					step{at: 6}, step{at: 9}, step{at: 12},
					step{at: 13, reload: func(s *Settings) { s.Resolution.Hold = hold }, want: refused, decide: refused},
					step{at: 15, want: "@orders=A/- orders=dial(a1) orders.sa=refuse(standby-unavailable) orders.ss=refuse(standby-unavailable)"})
			})
		}
	})
	t.Run("kept readings end when the node stops being the resolved node", func(t *testing.T) {
		// A kept reading that has not ended gets the tick as its end; a
		// current one and one that has ended stay as they are.
		rs := []model.Reading{reading("orders", model.ValueUp, false, ts(24)), reading("audit", model.ValueStandby, true, ts(24)),
			reading("billing", model.ValueUp, false, ts(3))}
		got := EndKept(rs, ts(6))
		if len(got) != 3 || !got[0].KeptUntil.Equal(ts(6)) || !got[1].KeptUntil.Equal(ts(24)) || !got[2].KeptUntil.Equal(ts(3)) ||
			!rs[0].KeptUntil.Equal(ts(24)) {
			t.Errorf("EndKept: %+v, from %+v", got, rs)
		}
		// a1's VPN list fails from 3 on; its last current round is 0, so its
		// readings would be kept until 21.
		f := dr21(t)
		f.run(
			// A suspect is still the resolved node: its kept Up counts.
			step{at: 3, in: "a1=N/timeout a2=A/Up,Standby", want: "a1=ACTIVE* A=Resolved(a1) @orders.val=Up~21/Standby orders=dial(a1,21)"},
			// a2 is confirmed: the kept readings of a1 end here ...
			step{at: 6, want: "a1=NOT_ACTIVE A=Resolved(a2) @orders.val=Up/Standby orders=dial(a2)",
				logs: []string{"INFO " + MsgKeptEnd + "|site=a|node=a1"}},
			// The activity goes back: a2 is the suspect target for a round.
			step{at: 9, in: "a1=A a2=N/Down,Down", want: "a1=NOT_ACTIVE a2=ACTIVE* A=Resolved(a2) @orders.val=not-up/Standby @orders=refuse(vpn-not-up)"},
			// ... and do not come back when a1 is the resolved node again:
			// the value is none until its VPN list answers.
			step{at: 12, want: "A=Resolved(a1) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)",
				nologs: []string{"INFO " + MsgKeptStart, "INFO " + MsgKeptEnd}},
			step{at: 15, want: "A=Resolved(a1) @orders.val=none/Standby orders=refuse(signal-lost)"},
			step{at: 18, in: "a1=A/Up,Standby", want: "@orders.val=Up/Standby @orders=A/B orders=dial(a1)"},
		)
	})
	t.Run("a node of an HA conflict keeps its readings, R30 point 9", func(t *testing.T) {
		// a2 claims activity and reads orders Down, so site a counts Up only
		// through a1, whose VPN list fails from 12 on (last current round 9,
		// end 30).
		conflict := func(t *testing.T) *fixture {
			t.Helper()
			f := dr21(t)
			f.run(step{at: 3, in: "a2=A/Down,Standby"}, step{at: 6, want: "A=Held(a1,21,ha-conflict)"}, step{at: 9})
			return f
		}
		f := conflict(t)
		f.run(
			step{at: 12, in: "a1=A/timeout b1=A/Up,Up", want: "@orders.val=Up~30/Up @orders=held(A/B,27) orders=held(a1,21,ha-conflict)"},
			// From the deadline a1 is no longer the resolved node, but it is a
			// node of the conflict: its kept Up keeps the DR conflict alive.
			step{at: 21, want: "A=Unresolved(ha-conflict) @orders.val=none/Up @orders=held(A/B,27) orders=refuse(ha-conflict)",
				nologs: []string{"INFO " + MsgKeptEnd}},
			step{at: 27, want: "A=Unresolved(ha-conflict) @orders=refuse(dr-conflict)"},
			// The kept Up of a1 ends at 9 + 21.
			step{at: 30, want: "A=Unresolved(ha-conflict) @orders.val=none/Up @orders=B/- orders=dial(b1)"},
		)
		// The end waits for the first result outside the conflict: a1 reads N
		// at 24, a2 is the resolved node and a1's kept readings end. They do
		// not come back with a1 at 27.
		g := conflict(t)
		g.run(
			step{at: 12, in: "a1=A/timeout", want: "@orders.val=Up~30/Standby @orders=A/B orders=held(a1,21,ha-conflict)"},
			step{at: 21, want: "A=Unresolved(ha-conflict) @orders=refuse(ha-conflict)", nologs: []string{"INFO " + MsgKeptEnd}},
			step{at: 24, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a2) @orders.val=not-up/Standby @orders=refuse(vpn-not-up)",
				logs: []string{"INFO " + MsgKeptEnd + "|site=a|node=a1"}},
			step{at: 27, in: "a1=A a2=N", want: "A=Resolved(a1) @orders.val=none/Standby @orders=refuse(signal-lost) orders=refuse(signal-lost)"},
		)
	})
}

// R1, R2 and R25 are rules of the prober and of the proxy and have no part
// in this package. R3, R5 and R6 reach it as samples; these tests name what
// the store does with them.

func TestR3PendingSample(t *testing.T) {
	f := dr11(t)
	// A request still running gives pending: it neither gives a latest A
	// nor takes it away (3.1), and the VPN readings are kept.
	f.run(step{at: 3, in: "a1=pending", want: "a1=ACTIVE A=Resolved(a1) @orders.val=Up~21/Standby orders=dial(a1,21)"})
	n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
	if !IsPending(n.Sample) || n.LatestSettled != model.SampleA || n.Suspect || n.FallRun != 1 || n.P1.Result != model.ResultPending {
		t.Errorf("node after a pending round: %+v", n)
	}
	// The answer of the next round is used as it comes.
	f.run(step{at: 6, in: "a1=A/Up,Standby", want: "a1=ACTIVE @orders.val=Up/Standby orders=dial(a1)"})
	if n, _ = f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"}); n.FallRun != 0 {
		t.Errorf("the fall run was not reset by the answer: %+v", n)
	}
}

func TestR5FailureIsNoAnswer(t *testing.T) {
	for _, class := range []string{"timeout", "connect", "tls", "auth", "redirect", "http", "execute", "parse"} {
		f := dr11(t)
		// A failure of P1 is a U with its class; of P2a it keeps the
		// readings and is never an absence.
		f.run(step{at: 3, in: "a1=" + class + " b1=A/" + class,
			want: "a1=ACTIVE* b1=ACTIVE @orders.val=Up~21/Standby~21 @orders=A/B @orders.absent=false"})
		a1, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
		b1, _ := f.store.Snapshot().Node(model.NodeID{Site: "b", Name: "b1"})
		if a1.Sample.Sample != model.SampleU || string(a1.Sample.Detail) != class || a1.LatestAnswer != model.SampleA ||
			string(b1.P2a.Result) != class || b1.Readings[0].Current || b1.Readings[0].Kind != model.ReadingText {
			t.Errorf("%s: a1 %+v, b1 %+v", class, a1, b1)
		}
	}
}

func TestR6RejectedCredentials(t *testing.T) {
	// An auth failure counts like any failure, and the rounds without an
	// attempt during the backoff count as U.
	f := haSteady(t)
	f.run(step{at: 3, in: "a1=auth", want: "a1=ACTIVE*"},
		step{at: 6, in: "a1=backoff", want: "a1=UNKNOWN A=Held(a1,21)"})
	n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
	if n.Sample.Detail != model.ResultBackoff || n.P1.Result != model.ResultBackoff {
		t.Errorf("node in backoff: %+v", n)
	}
	// Backoff on every node is a SEMP outage like a failure on every node.
	f.run(step{at: 9, in: "a2=auth", logs: []string{"ERROR " + MsgOutage + "|a/a1=backoff|a/a2=auth"}},
		step{at: 12, in: "a2=backoff", nologs: []string{"ERROR", "INFO " + MsgOutageEnd}})
	if !f.store.Snapshot().SempOutage().InForce {
		t.Errorf("no semp-outage while every node is in backoff")
	}
}
