package state

import (
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The timing figures of docs/plan/scenarios.md 3.7 (TM1 to TM12; TM4 is
// removed) at the defaults: interval 3 s, rise 2, fall 2, hold 15 s, SEMP
// timeout 3 s.

func TestTM1NodeTurningActiveIsConfirmed(t *testing.T) {
	for name, rounds := range map[string][]step{
		// Two A samples: the rounds at 3 and 6.
		"fast SEMP: 3 to 6 s": {
			{at: 3, in: "a2=A", want: "a2=NOT_ACTIVE"}, {at: 6, want: "a2=ACTIVE"}},
		// Every answer counts one round late.
		"answers of 2 to 3 s: 6 to 9 s": {
			{at: 3, in: "a2=N", want: "a2=NOT_ACTIVE"}, {at: 6, in: "a2=A", want: "a2=NOT_ACTIVE"}, {at: 9, want: "a2=ACTIVE"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := ha(t)
			f.steady("a1=N a2=N")
			f.run(rounds...)
		})
	}
}

func TestTM2NodeLeavesActive(t *testing.T) {
	// Always at the tick of its last A (0) + fall x interval: the round at 6.
	for name, samples := range map[string][2]string{
		"two N":                  {"a1=N", "a1=N"},
		"two failures":           {"a1=timeout", "a1=connect"},
		"pending, then U":        {"a1=pending", "a1=timeout"},
		"N and a failure mixed":  {"a1=N", "a1=tls"},
		"a backoff round counts": {"a1=auth", "a1=backoff"},
		"pending, then N":        {"a1=pending", "a1=N"},
		"N, then pending":        {"a1=N", "a1=pending"},
	} {
		t.Run(name, func(t *testing.T) {
			f := haSteady(t)
			f.run(step{at: 3, in: samples[0], want: "A=Resolved(a1)"}, step{at: 6, in: samples[1]})
			n, _ := f.store.Snapshot().Node(model.NodeID{Site: "a", Name: "a1"})
			if n.Verdict == model.VerdictActive || !n.LeftActive.Equal(f.at(6)) || !n.LastA.Equal(f.at(0)) {
				t.Errorf("verdict %s, left ACTIVE at %s, last A at %s", n.Verdict, f.secs(n.LeftActive), f.secs(n.LastA))
			}
		})
	}
}

func TestTM3HoldEnds(t *testing.T) {
	// Always at the tick of the target's last A + 21 s: the tick of the
	// verdict (6) plus 15 s.
	f := haSteady(t)
	f.run(step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout", want: "A=Held(a1,21)"},
		step{at: 18, want: "A=Held(a1,21)"},
		step{at: 20.5, clock: true, decide: "main=held(a1,21)"},
		step{at: 21, clock: true, decide: "main=refuse(signal-lost)"},
		step{at: 21, want: "A=Unresolved(signal-lost)"})
}

func TestTM5VPNStatusChangeIsSeen(t *testing.T) {
	// The next round: 0 to 3 s.
	f := dr11(t)
	f.run(step{at: 1, clock: true, want: "@orders=A/B"},
		step{at: 3, in: "a1=A/Standby,Standby b1=A/Up,Up", want: "@orders=B/A orders=dial(b1)"})
	// While SEMP takes 2 to 3 s the request running at the change gives no
	// answer in its round (pending, the first slow round) or the old status;
	// the change is seen one round later: 3 to 6 s.
	g := dr11(t)
	g.run(step{at: 3, in: "a1=A/pending b1=A/pending", want: "@orders.val=Up~21/Standby~21 @orders=A/B"},
		step{at: 6, in: "a1=A/Standby,Standby b1=A/Up,Up", want: "@orders=B/A orders=dial(b1)"})
}

func TestTM6ConflictDeclared(t *testing.T) {
	t.Run("ha-conflict 3 to 6 s after the second node claims", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a2=A", want: "A.open=false"}, step{at: 6, want: "A.ep=6-21:a1"})
	})
	t.Run("from its first A for a node still ACTIVE", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a2=A"}, step{at: 6, want: "A.open=true"}, step{at: 9, in: "a2=N", want: "a2=ACTIVE* A=Resolved(a1)"},
			step{at: 12, in: "a2=A", want: "A=Held(a1,21,ha-conflict)"})
	})
	t.Run("a running answer: one round later when it is A", func(t *testing.T) {
		f := haSteady(t)
		// The round at 6 resolves a2 on its fresh A (H40), so a2 is held.
		f.run(step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending", want: "A=Resolved(a2) A.open=false"},
			step{at: 9, in: "a1=A", want: "A.ep=9-24:a2"})
	})
	t.Run("a running answer that ends in a failure: no conflict", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending"}, step{at: 9, in: "a1=timeout", want: "A=Resolved(a2) A.open=false"})
	})
	t.Run("dr-conflict 0 to 3 s after the second site reads Up", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "b1=A/Up,Up", want: "@orders.ep=3-18:A/B"})
	})
	t.Run("dr-conflict for a returning node: at its confirmation", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.steady("a1=connect b1=A/Up,Up")
		// No round read site A as other than Up beside the dial of B, so the
		// episode holds nothing (R30 point 2, H41).
		f.run(step{at: 3, in: "a1=A/Up,Standby", want: "@orders.open=false"}, step{at: 6, want: "@orders.ep=6-21:-"})
	})
}

func TestTM7Start(t *testing.T) {
	f := ha(t)
	f.run(
		step{at: 0, in: "a1=A a2=N", lag: 2, want: "warm=true main=refuse(starting)"},
		// The first route resolves after the round at 3 (3 to 5 s), and
		// warm-up ends with the same round.
		step{at: 3, lag: 2, want: "warm=false main=dial(a1) mgmt=dial(a2)"},
		step{at: 6, lag: 2, want: "warm=false main=dial(a1)"},
	)
	// With answers of 2 to 3 s the first route resolves after the round at 6;
	// routes reset with signal-lost from the end of warm-up until then.
	g := ha(t)
	g.run(step{at: 0, in: "a1=pending a2=pending", want: "main=refuse(starting)"},
		step{at: 3, in: "a1=A a2=N", lag: 2, want: "warm=false main=refuse(signal-lost)"},
		step{at: 6, lag: 2, want: "main=dial(a1) warm=false"})
}

func TestTM8PublicationLag(t *testing.T) {
	f := haSteady(t)
	// A round with a silent node closes at tick + 2 s; the hold deadline is
	// absolute, counted from the tick.
	f.run(step{at: 3, in: "a1=pending", lag: 2},
		step{at: 6, in: "a1=timeout", lag: 2, want: "A=Held(a1,21) main=held(a1,21)"})
	r := f.store.Snapshot().Round()
	if !r.Tick.Equal(f.at(6)) || !r.Published.Equal(f.at(8)) || !r.ValidUntil.Equal(f.at(20)) || r.Synthetic || r.Number != 6 {
		t.Errorf("round %+v: want tick 6, published 8, valid until 20", r)
	}
}

func TestTM9Backstops(t *testing.T) {
	// 12 s: every published state is valid for (fall + 2) x interval, and
	// past it every route refuses. That is reached only when the watchdog
	// publishes nothing either.
	f := haSteady(t)
	if snap := f.store.Snapshot(); !snap.ValidUntil().Equal(f.at(12)) {
		t.Errorf("valid until %s, want 12", f.secs(snap.ValidUntil()))
	}
	f.run(step{at: 12, clock: true, decide: "main=dial(a1)"},
		step{at: 12.001, clock: true, decide: "main=refuse(signal-lost) mgmt=refuse(signal-lost)"})
	// 9 s: the watchdog of the prober counts (fall + 1) x interval from the
	// last publish, which the snapshot carries, so at the defaults it comes
	// before the 12 s. At 9 it marks the overdue round, the one scheduled
	// at 3 (design E46), and the store applies it like any other: every
	// node reads a failed U, one miss of two, and the state published then
	// is valid until 21.
	g := haSteady(t)
	if r := g.store.Snapshot().Round(); !r.Published.Equal(g.at(0)) {
		t.Errorf("published %s, want 0", g.secs(r.Published))
	}
	g.run(step{at: 3, lag: 6, watchdog: true, want: "a1=ACTIVE* a2=NOT_ACTIVE A=Resolved(a1) main=dial(a1) mgmt=dial(a2)", decide: "main=dial(a1)"},
		step{at: 12.001, clock: true, decide: "main=dial(a1) mgmt=dial(a2)"})
	if r := g.store.Snapshot().Round(); !r.Synthetic || r.Number != 5 || !r.Tick.Equal(g.at(3)) || !r.Published.Equal(g.at(9)) || !r.ValidUntil.Equal(g.at(21)) {
		t.Errorf("round %+v: want synthetic, number 5, tick 3, published 9, valid until 21", r)
	}
}

func TestTM10FailureWindowInCrash(t *testing.T) {
	t.Run("the new node is confirmed within the hold", func(t *testing.T) {
		// K = 7: a2 answers A from the round at 9 and is confirmed at 12.
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=pending", want: "main=dial(a1)"}, step{at: 6, in: "a1=timeout", want: "main=held(a1,21)"},
			step{at: 9, in: "a2=A", want: "main=held(a1,21)"},
			step{at: 12, want: "main=dial(a2)"})
	})
	t.Run("not confirmed by the end of the hold", func(t *testing.T) {
		// K = 19: immediate resets from 21 until a2 is confirmed at 24.
		f := haSteady(t)
		f.run(step{at: 3, in: "a1=pending"}, step{at: 6, in: "a1=timeout"},
			step{at: 18, want: "main=held(a1,21)"},
			step{at: 21, in: "a2=A", want: "main=refuse(signal-lost)"},
			step{at: 24, want: "main=dial(a2)"})
	})
}

func TestTM11KeptVPNReadingEnds(t *testing.T) {
	t.Run("21 s after the last round with a good reply", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "a1=A/timeout", want: "@orders.val=Up~21/Standby"},
			step{at: 18, want: "@orders.val=Up~21/Standby"}, step{at: 21, want: "@orders.val=none/Standby"})
	})
	t.Run("15 to 18 s when the list had no answer in its last round before", func(t *testing.T) {
		f := newFixture(t, dr11Settings())
		f.run(step{at: -9, in: steadyDR11}, step{at: -6, in: "a1=A/pending"}, step{at: -3, in: "a1=A/Up,Standby"},
			step{at: 0, in: "a1=A/pending"}, step{at: 3, in: "a1=A/timeout"},
			step{at: 15, want: "@orders.val=Up~18/Standby"}, step{at: 18, want: "@orders.val=none/Standby"})
	})
}

func TestTM12ConflictRefused(t *testing.T) {
	t.Run("ha-conflict `hold` after the declaration", func(t *testing.T) {
		f := conflictSC12(t)
		f.run(step{at: 18, want: "main=held(a1,21,ha-conflict)"},
			step{at: 20.9, clock: true, decide: "main=held(a1,21,ha-conflict)"},
			step{at: 21, clock: true, decide: "main=refuse(ha-conflict)"},
			step{at: 21, want: "main=refuse(ha-conflict)"})
		if got := f.gauge(model.GaugeSiteHAState, "a", "ha-conflict"); got != 1 {
			t.Errorf("site_ha_state ha-conflict = %v, want 1", got)
		}
	})
	t.Run("with a running answer: one round more", func(t *testing.T) {
		f := haSteady(t)
		f.run(step{at: 3, in: "a2=A"}, step{at: 6, in: "a1=pending"}, step{at: 9, in: "a1=A", want: "main=held(a2,24,ha-conflict)"},
			step{at: 24, want: "main=refuse(ha-conflict)"})
	})
	t.Run("dr-conflict 15 to 18 s after the second site reads Up", func(t *testing.T) {
		f := dr11(t)
		f.run(step{at: 3, in: "b1=A/Up,Up", want: "orders=held(a1,18,dr-conflict)"},
			step{at: 15, want: "orders=held(a1,18,dr-conflict)"},
			step{at: 18, clock: true, decide: "orders=refuse(dr-conflict)"},
			step{at: 18, want: "orders=refuse(dr-conflict)"})
		if got := f.gauge(model.GaugeVPNState, "orders", "dr-conflict"); got != 1 {
			t.Errorf("vpn_state dr-conflict = %v, want 1", got)
		}
	})
	t.Run("a returning node read as not Up first: `hold` after the declaration", func(t *testing.T) {
		// SC35: confirmed at 6 with the VPN not Up yet, Up at both from 9.
		f := newFixture(t, dr11Settings())
		f.steady("a1=connect b1=A/Up,Up")
		f.run(step{at: 3, in: "a1=A/Down,Standby"}, step{at: 6, want: "orders=dial(b1)"},
			step{at: 9, in: "a1=A/Up,Standby", want: "orders=held(b1,24,dr-conflict)"},
			step{at: 24, want: "orders=refuse(dr-conflict)"})
	})
	t.Run("a returning node that reads Up from its confirmation: at once", func(t *testing.T) {
		// The VPN was not seen settled: nothing is held (R30 point 2, H41).
		f := newFixture(t, dr11Settings())
		f.steady("a1=connect b1=A/Up,Up")
		f.run(step{at: 3, in: "a1=A/Up,Standby", want: "orders=dial(b1)"}, step{at: 6, want: "orders=refuse(dr-conflict)"})
	})
	t.Run("nothing held: refused at the declaration", func(t *testing.T) {
		f := ha(t)
		f.run(step{at: 0, in: "a1=A a2=A", want: "main=refuse(starting)"}, step{at: 3, want: "main=refuse(ha-conflict)"})
	})
}
