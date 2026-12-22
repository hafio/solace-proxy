package state

import (
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// The role-targeted routes of design 5 through the store, where the scenarios
// of docs/plan/scenarios.md leave a gap: a standby slot when the roles of the
// two sites change, and a named site behind an sni block.

// TestR21StandbySlotsFollowTheSwitch: the VPN value Standby becoming Up at B
// makes A the standby site (R21 rule 2), and the standby-site slots move to
// it; without an active site in between they give the reason of the VPN (R23
// row 3).
func TestR21StandbySlotsFollowTheSwitch(t *testing.T) {
	t.Run("A first, then B (SC32)", func(t *testing.T) {
		f := dr22(t)
		f.run(
			step{at: 3, in: "a1=A/Standby,Standby", want: "@orders=refuse(none-active) orders.sa=refuse(none-active) orders.ss=refuse(none-active) audit.sa=dial(a1)"},
			step{at: 9, in: "b1=A/Down,Up", want: "@orders=refuse(vpn-not-up) orders.sa=refuse(vpn-not-up) orders.ss=refuse(vpn-not-up)"},
			step{at: 12, in: "b1=A/Up,Up", want: "@orders=B/A orders=dial(b1) orders.as=dial(b2) orders.sa=dial(a1) orders.ss=dial(a2)"},
		)
	})
	t.Run("both within one round", func(t *testing.T) {
		f := dr22(t)
		f.run(step{at: 3, in: "a1=A/Standby,Standby b1=A/Up,Up",
			want: "@orders=B/A orders=dial(b1) orders.as=dial(b2) orders.sa=dial(a1) orders.ss=dial(a2)"})
	})
}

// TestR23Row6StandbyNodeSlotFollowsTheRoleInAnAsymmetricGroup: with two nodes
// at A and one at B, the slot that needs a second node resolves while its site
// is A and is refused while its site is B, whichever way the roles move
// (design 5).
func TestR23Row6StandbyNodeSlotFollowsTheRoleInAnAsymmetricGroup(t *testing.T) {
	f := dr21(t)
	f.run(
		step{at: 3, want: "@orders=A/B orders.as=dial(a2) orders.ss=refuse(standby-unavailable)"},
		step{at: 6, in: "a1=A/Standby,Standby", want: "orders.as=refuse(none-active) orders.ss=refuse(none-active)"},
		step{at: 9, in: "b1=A/Up,Up", want: "@orders=B/A orders=dial(b1) orders.as=refuse(standby-unavailable) orders.ss=dial(a2)"},
		step{at: 12, in: "b1=A/Standby,Up", want: "orders.as=refuse(none-active) orders.ss=refuse(none-active)"},
		step{at: 15, in: "a1=A/Up,Standby", want: "@orders=A/B orders=dial(a1) orders.as=dial(a2) orders.ss=refuse(standby-unavailable)"},
	)
}

// TestDesign5NamedSiteBehindSNI: an SNI route and the SNI default that name a
// site rest on the HA result of that site alone (R23 rows 1 and 5 to 8), as a
// listener does: no VPN gate, and nothing of the other site.
func TestDesign5NamedSiteBehindSNI(t *testing.T) {
	set := dr22Settings()
	first := len(model.RouteIDs(set.Listeners))
	set.Listeners = append(set.Listeners, model.ListenerSpec{
		Name:   "tls",
		Routes: []model.RouteSpec{{Name: "sni-0", Host: "a.example", Target: model.Target{Site: "a", Node: model.SelectorActive}}},
		SNI:    &model.SNIPolicy{Default: &model.RouteSpec{Name: "sni-default", Target: model.Target{Site: "b", Node: model.SelectorStandby}}},
	})
	f := newFixture(t, set)
	// outcomes checks the two routes of the sni block; the harness names a
	// route by its listener, which has two here.
	outcomes := func(at float64, route, fallback string) {
		t.Helper()
		for i, want := range []string{route, fallback} {
			r, ok := f.store.Snapshot().Route(model.RouteIndex(first + i))
			if got := f.outcomeText(r.Outcome); !ok || r.ID.Listener != "tls" || got != want {
				t.Errorf("t=%v: route %s = %s, want %s", at, r.ID, got, want)
			}
		}
	}
	outcomes(0, "refuse(starting)", "refuse(starting)")
	f.steady(steadyDR22)
	outcomes(0, "dial(a1)", "dial(b2)")

	// No VPN gate: both VPNs are down at both sites.
	f.run(step{at: 3, in: "a1=A/Down,Down b1=A/Down,Down", want: "orders=refuse(vpn-not-up) audit=refuse(vpn-not-up) sitea=dial(a1) sitea.sb=dial(a2)"})
	outcomes(3, "dial(a1)", "dial(b2)")

	// An HA conflict at B: no standby node there while it is held, then the
	// site's reason. A's route does not notice.
	f.run(step{at: 6, in: "b2=A/Down,Down"}, step{at: 9, want: "B=Held(b1,24,ha-conflict)"})
	outcomes(9, "dial(a1)", "refuse(standby-unavailable)")
	f.run(step{at: 24, want: "B=Unresolved(ha-conflict)"})
	outcomes(24, "dial(a1)", "refuse(ha-conflict)")

	// a1 gives up the activity: A's own result, whatever B does.
	f.run(step{at: 27, in: "a1=N/Down,Down b2=N/Down,Down"}, step{at: 30, want: "A=Unresolved(none-active) sitea=refuse(none-active)"})
	outcomes(30, "refuse(none-active)", "dial(b2)")
}
