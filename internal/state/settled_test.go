package state

import (
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// The mark of R30 point 2 (H41, E64): a conflict is held only for a pair,
// the two nodes of a site or the two sites of a VPN, that was seen settled
// in the present run of dial results. The rule itself is NextSettled and
// NextSettledVPN; the store keeps the mark per site and per VPN. The held
// target without the mark is in TestR13/rule1, TestR21/rule1 and
// TestR30ConflictHold/point2, the scenarios in TestSC65, TestSC35, TestSC39,
// TestSC27, TestSC66 and TestSC67, and the invariants in TestStoreInvariants.

func TestNextSettled(t *testing.T) {
	nodes := func(a1, a2 model.NodeSample) []NodeFacts {
		return two(NodeFacts{Sample: a1}, NodeFacts{Sample: a2})
	}
	resolved := model.ResolvedResult("a1")
	held := model.HeldResult("a1", ts(21), model.ReasonSignalLost)
	for _, tc := range []struct {
		name   string
		before bool
		result model.SiteResult
		nodes  []NodeFacts
		want   bool
	}{
		{"a fresh N beside a Resolved sets it", false, resolved, nodes(sampleA(), sampleN()), true},
		{"a fresh N beside a Held sets it", false, held, nodes(sampleTimeout(), sampleN()), true},
		{"the dialled node's own N does not", false, resolved, nodes(sampleN(), sampleTimeout()), false},
		{"an A is not an N", false, resolved, nodes(sampleA(), sampleA()), false},
		{"an X is not an N", false, resolved, nodes(sampleA(), sampleX()), false},
		{"a running answer is not an N", false, resolved, nodes(sampleA(), samplePending()), false},
		{"a failure is not an N", false, resolved, nodes(sampleA(), sampleTimeout()), false},
		{"a one-node site has no pair", false, resolved, []NodeFacts{{Name: "a1", Sample: sampleA()}}, false},
		{"kept through a Resolved without an N", true, resolved, nodes(sampleA(), sampleTimeout()), true},
		{"kept through a Held", true, held, nodes(sampleTimeout(), sampleTimeout()), true},
		{"kept through a conflict hold", true, model.HeldResult("a1", ts(21), model.ReasonHAConflict), nodes(sampleA(), sampleA()), true},
		{"kept when the target changes inside the run", true, model.ResolvedResult("a2"), nodes(samplePending(), sampleA()), true},
		{"a re-evaluation, which has no samples, keeps it", true, resolved, nil, true},
		{"and never sets it", false, resolved, nil, false},
		{"cleared by Unresolved(signal-lost)", true, model.UnresolvedResult(model.ReasonSignalLost), nodes(sampleTimeout(), sampleN()), false},
		{"cleared by Unresolved(none-active)", true, model.UnresolvedResult(model.ReasonNoneActive), nodes(sampleN(), sampleN()), false},
		{"cleared by Unresolved(ha-conflict)", true, model.UnresolvedResult(model.ReasonHAConflict), nodes(sampleA(), sampleA()), false},
	} {
		if got := NextSettled(tc.before, tc.result, tc.nodes); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestNextSettledVPN(t *testing.T) {
	sites := func(a, b model.VPNValue, keptB bool) []VPNSite {
		out := []VPNSite{vsite("a", a, model.ResolvedResult("n")), vsite("b", b, model.ResolvedResult("n"))}
		out[1].Value.Kept = keptB
		return out
	}
	pair := model.VPNResult{ActiveSite: "a", StandbySite: "b"}
	alone := model.VPNResult{ActiveSite: "a"}
	heldPair := model.VPNResult{ActiveSite: "a", StandbySite: "b", ConflictHeld: true, Deadline: ts(18)}
	for _, tc := range []struct {
		name   string
		before bool
		result model.VPNResult
		sites  []VPNSite
		want   bool
	}{
		{"a current Standby at the other site sets it", false, pair, sites(model.ValueUp, model.ValueStandby, false), true},
		{"a current not-up at the other site sets it", false, alone, sites(model.ValueUp, model.ValueNotUp, false), true},
		{"a kept reading does not", false, pair, sites(model.ValueUp, model.ValueStandby, true), false},
		{"no reading does not", false, alone, sites(model.ValueUp, model.ValueNone, false), false},
		{"Up at the other site does not", false, heldPair, sites(model.ValueUp, model.ValueUp, false), false},
		{"the reading of the active site itself does not", false, model.VPNResult{ActiveSite: "b"}, sites(model.ValueNone, model.ValueStandby, false), false},
		{"kept through a result without such a reading", true, alone, sites(model.ValueUp, model.ValueNone, false), true},
		{"kept through a held picture", true, heldPair, sites(model.ValueUp, model.ValueUp, false), true},
		{"kept when the active site changes inside the run", true, model.VPNResult{ActiveSite: "b"}, sites(model.ValueNone, model.ValueUp, false), true},
		{"a re-evaluation, which passes no values, keeps it", true, pair, nil, true},
		{"and never sets it", false, pair, nil, false},
		{"cleared by dr-conflict", true, model.VPNResult{Reason: model.ReasonDRConflict}, sites(model.ValueUp, model.ValueUp, false), false},
		{"cleared by ha-conflict", true, model.VPNResult{Reason: model.ReasonHAConflict}, sites(model.ValueNone, model.ValueStandby, false), false},
		{"cleared by signal-lost", true, model.VPNResult{Reason: model.ReasonSignalLost}, sites(model.ValueNone, model.ValueStandby, false), false},
		{"cleared by none-active", true, model.VPNResult{Reason: model.ReasonNoneActive}, sites(model.ValueStandby, model.ValueStandby, false), false},
		{"cleared by vpn-not-up", true, model.VPNResult{Reason: model.ReasonVPNNotUp}, sites(model.ValueNotUp, model.ValueStandby, false), false},
	} {
		if got := NextSettledVPN(tc.before, tc.result, tc.sites); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	// ResolveVPN passes the values of a round and none in a re-evaluation,
	// whose readings are those of the last round.
	in := VPNInput{Sites: sites(model.ValueUp, model.ValueStandby, false), Tick: ts(3), Hold: 15 * sec, Fall: 2}
	if out := ResolveVPN(in); out.Result.ActiveSite != "a" || !out.Settled {
		t.Errorf("a round: outcome %+v, want site a and the mark set", out)
	}
	in.Reeval = true
	if out := ResolveVPN(in); out.Result.ActiveSite != "a" || out.Settled {
		t.Errorf("a re-evaluation: outcome %+v, want site a and no mark", out)
	}
}

// TestR30SeenSettledSite follows the mark of a site through the store.
func TestR30SeenSettledSite(t *testing.T) {
	t.Run("set by one N beside a dial", func(t *testing.T) {
		f := ha(t)
		f.run(
			// A start: a2 does not answer. a1 is served from 3 without the
			// mark.
			step{at: 0, in: "a1=A a2=connect", want: "A.seen=false"},
			step{at: 3, want: "A=Resolved(a1) A.seen=false"},
			// One N from a2 beside the dial of a1 sets it ...
			step{at: 6, in: "a2=N", want: "a2=NOT_ACTIVE A=Resolved(a1) A.seen=true"},
			// ... and it stays when a2 goes silent again.
			step{at: 9, in: "a2=connect", want: "A=Resolved(a1) A.seen=true"},
		)
	})
	t.Run("not by the N of the dialled node", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=connect"}, step{at: 3, want: "A=Resolved(a1) A.seen=false"},
			// a1 is a suspect and still the target (R13 rule 3): its own N is
			// not a standby seen beside it.
			step{at: 6, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1) A.seen=false"},
		)
	})
	t.Run("kept through a Held, cleared by signal-lost, set in a new run", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a2=connect", want: "A=Resolved(a1) A.seen=true"},
			step{at: 6, in: "a1=connect", want: "a1=ACTIVE* A=Resolved(a1) A.seen=true"},
			// The hold of R14 is a dial: the run goes on.
			step{at: 9, want: "a1=UNKNOWN A=Held(a1,24) A.seen=true"},
			// An Unresolved result ends the run.
			step{at: 24, want: "A=Unresolved(signal-lost) A.seen=false"},
			// An N beside a refusal sets nothing ...
			step{at: 27, in: "a1=A a2=N", want: "a2=NOT_ACTIVE A=Unresolved(signal-lost) A.seen=false"},
			// ... and the first Resolved begins a run, here with a2's N in
			// the same round.
			step{at: 30, want: "A=Resolved(a1) A.seen=true"},
		)
	})
	t.Run("kept through an H40 switch and a conflict hold, cleared by ha-conflict", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=A a2=A", want: "A=Resolved(a1) A.seen=true"},
			// The target changes to a2 inside the run (R13 rule 1, H40).
			step{at: 6, in: "a1=pending", want: "A=Resolved(a2) A.seen=true"},
			// The mark is the pair's, not a node's: a2 is held.
			step{at: 9, in: "a1=A", want: "A=Held(a2,24,ha-conflict) A.seen=true"},
			step{at: 24, want: "A=Unresolved(ha-conflict) A.seen=false"},
			// A conflict that ends on an N answer is seen settled in that
			// round.
			step{at: 27, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a2) A.seen=true"},
		)
	})
	t.Run("cleared by none-active", func(t *testing.T) {
		f := haSteady(t)
		f.run(
			step{at: 3, in: "a1=N", want: "a1=ACTIVE* A=Resolved(a1) A.seen=true"},
			step{at: 6, want: "A=Unresolved(none-active) A.seen=false"},
		)
	})
	t.Run("a watchdog round has no answers: it never sets the mark", func(t *testing.T) {
		f := ha(t)
		f.run(
			step{at: 0, in: "a1=A a2=connect"}, step{at: 3, want: "A=Resolved(a1) A.seen=false"},
			// The N that a2 would have answered is not read (R28).
			step{at: 6, in: "a2=N", watchdog: true, want: "a1=ACTIVE* A=Resolved(a1) A.seen=false"},
			step{at: 9, want: "a2=NOT_ACTIVE A=Resolved(a1) A.seen=true"},
			// Watchdog rounds keep it through the dials and clear it with the
			// Unresolved result.
			step{at: 12, watchdog: true, want: "A=Resolved(a1) A.seen=true"},
			step{at: 15, watchdog: true, want: "a1=UNKNOWN A=Held(a1,30) A.seen=true"},
			step{at: 30, watchdog: true, want: "A=Unresolved(signal-lost) A.seen=false"},
		)
	})
	t.Run("reload", func(t *testing.T) {
		hold := func(d int) func(*Settings) {
			return func(s *Settings) { s.Resolution.Hold = time.Duration(d) * sec }
		}
		// A site whose nodes are unchanged keeps the mark, with its result.
		f := haSteady(t)
		f.run(step{at: 3, in: "a2=connect"}, step{at: 4, reload: hold(10), want: "A=Resolved(a1) A.seen=true"})
		// A node whose identity changed makes a new pair. The re-evaluation
		// has no samples and does not set the mark; a2's next N does.
		g := haSteady(t)
		g.run(
			step{at: 1, reload: func(s *Settings) { s.Nodes[1].Host = "other.example" }, want: "a2=UNKNOWN A=Resolved(a1) A.seen=false"},
			step{at: 3, want: "a2=NOT_ACTIVE A=Resolved(a1) A.seen=true"},
		)
		// A kept conflict hold keeps the mark; published as a refusal past
		// its lowered deadline it ends the run (R30 point 6).
		h := conflictSC12(t)
		h.run(
			step{at: 9},
			step{at: 10, reload: hold(10), want: "A=Held(a1,16,ha-conflict) A.seen=true"},
			step{at: 13, reload: hold(5), want: "A=Unresolved(ha-conflict) A.seen=false"},
		)
		// A site computed again in a conflict is refused, without the mark;
		// the N that ends the conflict sets it.
		k := conflictSC12(t)
		k.run(
			step{at: 9},
			step{at: 10, reload: func(s *Settings) { s.Nodes[1].ProbeHost = "probe.example" }, want: "A=Unresolved(ha-conflict) A.seen=false"},
			step{at: 12, in: "a2=N", want: "A=Resolved(a1) A.seen=true"},
		)
	})
}

// TestR30SeenSettledVPN follows the mark of a VPN through the store.
func TestR30SeenSettledVPN(t *testing.T) {
	t.Run("set by one current reading other than Up beside a dial", func(t *testing.T) {
		for status, pair := range map[string]string{"Standby": "A/B", "Down": "A/-"} {
			f := newFixture(t, dr11Settings())
			f.run(
				// A start: site B does not answer. A is served from 3 without
				// the mark; audit, with no value at B, is refused.
				step{at: 0, in: "a1=A/Up,Standby b1=connect", want: "@orders.seen=false"},
				step{at: 3, want: "@orders=A/- @orders.seen=false @audit=refuse(signal-lost) @audit.seen=false"},
				// b1's first answer: not confirmed, so site B has no value yet.
				step{at: 6, in: "b1=A/" + status + ",Up", want: "b1=UNKNOWN @orders.val=Up/none @orders.seen=false"},
				// Confirmed: the reading at B is current and not Up.
				step{at: 9, want: "@orders=" + pair + " @orders.seen=true @audit=B/A @audit.seen=true"},
			)
		}
	})
	t.Run("not by a kept reading, nor in a watchdog round", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(
			step{at: 0, in: "a1=A/Down,Standby b1=A/Standby,Up"},
			// B's Standby is current beside a refusal: nothing is set.
			step{at: 3, want: "@orders=refuse(vpn-not-up) @orders.seen=false"},
			// A turns Up while B's list fails: B's Standby is a kept reading.
			step{at: 6, in: "a1=A/Up,Standby b1=A/timeout", want: "@orders.val=Up/Standby~24 @orders=A/B @orders.seen=false"},
			// A watchdog round has kept readings only (R28).
			step{at: 9, watchdog: true, want: "@orders=A/B @orders.seen=false"},
			// B's first current reading beside the dial of A is Up: refused
			// at once.
			step{at: 12, in: "b1=A/Up,Up", want: "@orders.val=Up/Up @orders=refuse(dr-conflict) @orders.ep=12-27:- @orders.seen=false orders=refuse(dr-conflict)",
				logs: []string{"ERROR " + MsgConflict + "|kind=dr-conflict|vpn=orders|held=\"" + HeldNotSettled + "\""}},
		)
	})
	t.Run("kept through a held picture and a change of the active site", func(t *testing.T) {
		// SC51 on one node per site: B is promoted while the lost site A is
		// held, and no refusal is published in between.
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=connect"}, step{at: 6, want: "A=Held(a1,21) @orders.seen=true"},
			step{at: 9, in: "b1=A/Up,Up", want: "@orders=held(A/B,24) @orders.seen=true"},
			// The active site changes inside the run of dial results.
			step{at: 21, want: "@orders.val=none/Up @orders=B/- @orders.seen=true orders=dial(b1)"},
			step{at: 24, in: "a1=A/Up,Standby", want: "a1=UNKNOWN @orders.open=false"},
			// A returns still active: the pair was seen settled, B is held.
			step{at: 27, want: "a1=ACTIVE @orders=held(B/-,42) @orders.seen=true orders=held(b1,42,dr-conflict)"},
			step{at: 42, want: "@orders=refuse(dr-conflict) @orders.seen=false"},
		)
	})
	t.Run("cleared by a refusal, set again by the next such reading", func(t *testing.T) {
		f := dr11(t)
		f.run(
			step{at: 3, in: "a1=A/Down,Standby", want: "@orders=refuse(vpn-not-up) @orders.seen=false"},
			step{at: 6, in: "a1=A/Up,Standby", want: "@orders=A/B @orders.seen=true"},
			step{at: 9, in: "a1=A/Standby,Standby", want: "@orders=refuse(none-active) @orders.seen=false"},
		)
	})
	t.Run("reload", func(t *testing.T) {
		hold := func(d int) func(*Settings) {
			return func(s *Settings) { s.Resolution.Hold = time.Duration(d) * sec }
		}
		// A VPN whose inputs are unchanged keeps the mark, with its result.
		f := dr11(t)
		f.run(step{at: 1, reload: hold(10), want: "@orders=A/B @orders.seen=true"})
		// A VPN that is computed again loses it, and the re-evaluation does
		// not set it from the readings of the last round. A pinned VPN can
		// carry the mark, which the removal of the pin clears again.
		g := dr11(t)
		g.run(
			step{at: 1, reload: func(s *Settings) { s.VPNs[0].PinnedSite = "a" }, want: "@orders=A/- @orders.seen=false"},
			step{at: 3, want: "@orders=A/- @orders.seen=true"},
			step{at: 4, reload: func(s *Settings) { s.VPNs[0].PinnedSite = "" }, want: "@orders=A/B @orders.seen=false"},
			step{at: 6, want: "@orders=A/B @orders.seen=true"},
		)
		// The resolved node of a site is an input of the VPN: when its
		// identity changes the VPN is computed again.
		h := dr11(t)
		h.run(
			step{at: 1, reload: func(s *Settings) { s.Nodes[1].Host = "other.example" }, want: "b1=UNKNOWN @orders=A/- @orders.seen=false"},
			step{at: 3, want: "b1=UNKNOWN @orders.seen=false"},
			step{at: 6, want: "b1=ACTIVE @orders=A/B @orders.seen=true"},
		)
		// A kept conflict hold keeps the mark; refused past its lowered
		// deadline it ends the run (R30 point 6).
		k := dr11(t)
		k.run(
			step{at: 3, in: "b1=A/Up,Up", want: "@orders=held(A/B,18) @orders.seen=true"}, step{at: 9},
			step{at: 10, reload: hold(10), want: "@orders=held(A/B,13) @orders.seen=true"},
			step{at: 11, reload: hold(5), want: "@orders=refuse(dr-conflict) @orders.seen=false"},
		)
	})
}
